package web

import (
	"net/http"
	"slices"
	"testing"

	"github.com/jmeekerdev/niriban/internal/config"
)

func templateRig(t *testing.T) *rig {
	r := newRig(t)
	r.srv.TemplatesDir = t.TempDir()
	r.srv.JiraConfig = config.Jira{WorkspaceRoot: "/w", Launch: [][]string{{"brave", "{url}"}, {"foot", "-D", "{dir}"}}}
	return r
}

func TestTemplatesListShowsTheDefaultLaunch(t *testing.T) {
	r := templateRig(t)
	config.SaveTemplate(r.srv.TemplatesDir, config.Template{ID: "ops", Name: "Ops", Projects: []string{"OPS"}, Launch: [][]string{{"foot"}}})
	var got Templates
	if code := r.do(t, "GET", "/api/templates", "", &got); code != 200 {
		t.Fatal(code)
	}
	if len(got.Templates) != 1 || got.Templates[0].ID != "ops" || len(got.Default) != 2 || got.Dir != r.srv.TemplatesDir {
		t.Fatalf("got %+v", got)
	}
}

func TestSaveTemplateRenamesAndRefusesClashes(t *testing.T) {
	r := templateRig(t)
	body := `{"template":{"id":"ops","name":"Ops","projects":["OPS"],"launch":[["foot"]]}}`
	if code := r.do(t, "POST", "/api/templates", body, nil); code != 200 {
		t.Fatalf("save: %d", code)
	}
	if code := r.do(t, "POST", "/api/templates", body, nil); code != http.StatusConflict {
		t.Fatalf("a new template over an old one: %d", code)
	}
	if code := r.do(t, "POST", "/api/templates", `{"was":"ops","template":{"id":"ops","name":"Ops 2","launch":[["foot"]]}}`, nil); code != 200 {
		t.Fatalf("update: %d", code)
	}
	var got Templates
	if code := r.do(t, "POST", "/api/templates", `{"was":"ops","template":{"id":"infra","name":"Infra","launch":[["foot"]]}}`, &got); code != 200 {
		t.Fatalf("rename: %d", code)
	}
	if len(got.Templates) != 1 || got.Templates[0].ID != "infra" {
		t.Fatalf("after rename %+v", got.Templates)
	}
	if code := r.do(t, "POST", "/api/templates", `{"template":{"id":"x","name":"","launch":[["foot"]]}}`, nil); code != http.StatusBadRequest {
		t.Fatalf("invalid: %d", code)
	}
	if code := r.do(t, "DELETE", "/api/templates/infra", "", &got); code != 200 || len(got.Templates) != 0 {
		t.Fatalf("delete: %d %+v", code, got)
	}
}

func TestPreviewTemplateFillsCommandsAndNamesThePick(t *testing.T) {
	r := templateRig(t)
	config.SaveTemplate(r.srv.TemplatesDir, config.Template{ID: "db", Name: "DB", KeyRegex: "^OPS-1", Launch: [][]string{{"foot"}}})
	var got TemplatePreview
	body := `{"key":"OPS-12","template":{"id":"ops","name":"","projects":["OPS"],"launch":[["foot","ssh","{key}"],["x","{ai_user}"]]}}`
	if code := r.do(t, "POST", "/api/templates/preview", body, &got); code != 200 {
		t.Fatal(code)
	}
	if len(got.Commands) != 1 || !slices.Equal(got.Commands[0], []string{"foot", "ssh", "OPS-12"}) {
		t.Fatalf("commands %v", got.Commands)
	}
	if got.Picks != "db" || got.Error == "" {
		t.Fatalf("picks %q error %q", got.Picks, got.Error)
	}
	r.do(t, "POST", "/api/templates/preview", `{"key":"OPS-200","template":{"id":"ops","projects":["OPS"],"launch":[]}}`, &got)
	if got.Picks != "ops" {
		t.Fatalf("draft should claim OPS-200, picks %q", got.Picks)
	}
}

func TestOpenWithTemplate(t *testing.T) {
	r := templateRig(t)
	if code := r.do(t, "POST", "/api/templates/db/open", `{"key":"ops-3"}`, nil); code != http.StatusAccepted {
		t.Fatalf("open: %d", code)
	}
	if code := r.do(t, "POST", "/api/templates/db/open", `{"key":"nope"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("bad key: %d", code)
	}
	if !slices.Equal(r.opened, []string{"OPS-3 db"}) {
		t.Fatalf("opened %v", r.opened)
	}
}
