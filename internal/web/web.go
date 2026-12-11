// Package web serves niriban's local web UI (board and day editor) and its JSON API on loopback.
package web

import (
	"crypto/subtle"
	"embed"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/jira"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/remind"
	"github.com/jmeekerdev/niriban/internal/store"
)

//go:embed static
var static embed.FS

// Jira is the slice of the Jira client the board needs.
type Jira interface {
	Mine() ([]jira.Issue, error)
	Browse(key string) string
	Finish(key string) (string, error)
}

// Server holds what the UI reads and the actions it may take.
type Server struct {
	Store         *store.Store
	Hub           *live.Hub
	Opt           *attrib.Options
	MinReport     time.Duration
	Jira          Jira                       // nil when Jira isn't configured
	FinishTickets bool                       // marking a ticket Done also moves it to Done in Jira
	Open          func(key, template string) // opens a ticket's workspace, in the background; "" picks the template
	Emit          func(event.Wire) error     // records a manual event as if sent on the user socket
	Token         string
	Addr          string // host:port the UI is served on
	Now           func() time.Time
	Log           *slog.Logger
	RulesFile     string         // the editable rules, see config.RulesFileFor
	FixedRules    []config.Rule  // config.toml's, shown but not editable
	UserRules     []config.Rule  // what RulesFile holds; guarded by mu once serving
	OnRules       func()         // called after the rules or reminders change, e.g. to republish the state
	Reminders     *remind.Engine // the daily goal and reminders
	TemplatesDir  string         // workspace templates, see config.Template
	JiraConfig    config.Jira    // fills templates' placeholders; its launch is the default template

	mu      sync.Mutex
	issues  []jira.Issue
	jiraErr string
	fetched time.Time
}

const cookieName = "niriban_web"

// public paths are fetched by the browser without cookies (app install); they hold nothing private.
var public = map[string]bool{"/manifest.webmanifest": true, "/icon.svg": true}

// Handler serves the UI and API behind the host, cookie and origin checks.
func (s *Server) Handler() http.Handler {
	files, _ := fs.Sub(static, "static")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	mux.HandleFunc("GET /login", s.login)
	mux.HandleFunc("GET /api/board", s.getBoard)
	mux.HandleFunc("POST /api/tasks", s.addTask)
	mux.HandleFunc("POST /api/tasks/{id}/{action}", s.taskAction)
	mux.HandleFunc("DELETE /api/tasks/{id}", s.dropTask)
	mux.HandleFunc("POST /api/plan", s.planTask)
	mux.HandleFunc("DELETE /api/plan/{id}", s.unplanTask)
	mux.HandleFunc("GET /api/day", s.getDay)
	mux.HandleFunc("GET /api/week", s.getWeek)
	mux.HandleFunc("POST /api/entries", s.addEntry)
	mux.HandleFunc("POST /api/timer/start", s.startTimer)
	mux.HandleFunc("POST /api/timer/stop", s.stopTimer)
	mux.HandleFunc("GET /api/reminders", s.getReminders)
	mux.HandleFunc("PUT /api/reminders", s.saveReminders)
	mux.HandleFunc("POST /api/prompts", s.answerPrompt)
	mux.HandleFunc("GET /api/state", s.streamState)
	mux.HandleFunc("GET /api/rules", s.getRules)
	mux.HandleFunc("PUT /api/rules", s.saveRules)
	mux.HandleFunc("POST /api/rules/preview", s.previewRules)
	mux.HandleFunc("GET /api/templates", s.getTemplates)
	mux.HandleFunc("POST /api/templates", s.saveTemplate)
	mux.HandleFunc("POST /api/templates/preview", s.previewTemplate)
	mux.HandleFunc("DELETE /api/templates/{id}", s.deleteTemplate)
	mux.HandleFunc("POST /api/templates/{id}/open", s.openTemplate)
	return s.guard(mux)
}

// guard refuses other hosts (DNS rebinding), requests without the cookie, and cross-site writes.
func (s *Server) guard(next http.Handler) http.Handler {
	want := []byte(s.Token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hostOK(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		if public[r.URL.Path] || r.URL.Path == "/login" {
			next.ServeHTTP(w, r)
			return
		}
		c, err := r.Cookie(cookieName)
		if err != nil || subtle.ConstantTimeCompare([]byte(c.Value), want) != 1 {
			http.Error(w, "not signed in: open the link `niriban web` prints", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// hostOK accepts the listen address itself or localhost on its port.
func (s *Server) hostOK(host string) bool {
	if host == s.Addr {
		return true
	}
	_, port, err := net.SplitHostPort(s.Addr)
	return err == nil && host == "localhost:"+port
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("t")), []byte(s.Token)) != 1 {
		http.Error(w, "bad or missing token: open the link `niriban web` prints", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: s.Token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteStrictMode, MaxAge: 400 * 24 * 3600})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
