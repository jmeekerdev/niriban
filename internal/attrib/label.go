package attrib

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

// browserLabel names a tab by its site: Jira, Slack, Outlook, SharePoint, GitHub, Teams, else its domain.
func browserLabel(rawURL, title string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return "Browser"
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	switch {
	case strings.HasSuffix(host, ".atlassian.net"):
		if k := anyJira.find(u.Path + " " + title); k != "" {
			return "Jira " + k
		}
		return "Jira"
	case host == "app.slack.com":
		return slackLabel(title)
	case strings.HasPrefix(host, "outlook."):
		if strings.Contains(u.Path, "/calendar") {
			return "Calendar (Outlook)"
		}
		return "Email (Outlook)"
	case strings.HasSuffix(host, ".sharepoint.com") || host == "onedrive.live.com":
		if t := officeSuffix.ReplaceAllString(title, ""); t != "" {
			return "Doc: " + t
		}
		return "SharePoint"
	case host == "github.com":
		if parts := strings.Split(strings.Trim(u.Path, "/"), "/"); len(parts) >= 2 && !slices.Contains(githubPages, parts[0]) {
			return "GitHub: " + parts[0] + "/" + parts[1]
		}
		return "GitHub"
	case strings.HasPrefix(host, "teams."):
		return "Teams"
	}
	return "Web: " + host
}

var (
	officeSuffix = regexp.MustCompile(`\s+[-–|]\s+(Microsoft )?(Word|Excel|PowerPoint|OneNote|SharePoint|OneDrive)( Online)?$`)
	githubPages  = []string{"settings", "notifications", "orgs", "search", "pulls", "issues", "marketplace", "explore"}
	unreadPrefix = regexp.MustCompile(`^(\(\d+\)|\*|!)\s+`)
	slackTitle   = regexp.MustCompile(`^(.+?) \((Channel|DM|Group DM)\)`)
)

// slackLabel reads Slack's "<name> (Channel|DM) - <workspace> - Slack" tab title.
func slackLabel(title string) string {
	m := slackTitle.FindStringSubmatch(unreadPrefix.ReplaceAllString(title, ""))
	switch {
	case m == nil:
		return "Slack"
	case m[2] == "Channel":
		return "Slack: #" + m[1]
	}
	return "Slack: @" + m[1]
}

// Parts of a Teams title that say where you are rather than which meeting it is.
var teamsNoise = []string{"Microsoft Teams", "Teams", "Calendar", "Chat", "Activity", "Meeting join", "Meeting compact view"}

// Teams appends the signed-in account's tag, e.g. "(External)"; it is not part of the name.
var accountTag = regexp.MustCompile(`\s*\(External\)$`)

// meetingName extracts the meeting's name from a call tab's title, or "" when it has none.
func meetingName(title string) string {
	for _, p := range strings.Split(unreadPrefix.ReplaceAllString(title, ""), " | ") {
		if p = strings.TrimSpace(accountTag.ReplaceAllString(p, "")); p != "" && !slices.Contains(teamsNoise, p) {
			return p
		}
	}
	return ""
}

// callName names a call from its tab: Slack's title shows the channel being read, not the huddle's.
func callName(rawURL, title string) string {
	if u, err := url.Parse(rawURL); err == nil && u.Hostname() == "app.slack.com" {
		return slackHuddle
	}
	return meetingName(title)
}

const slackHuddle = "Slack huddle"

var huddleTitle = regexp.MustCompile(`^(\S.*?) - .+ - Slack$`)

// huddleName reads the conversation from Slack's huddle popup title, "<conversation> - <workspace> - Slack".
func huddleName(title string) string {
	if m := huddleTitle.FindStringSubmatch(title); m != nil {
		return m[1]
	}
	return ""
}

// joining reports Teams' pre-join screen, which already holds the camera.
func joining(title string) bool { return strings.Contains(title, "| Meeting join |") }

// jira finds issue keys, optionally restricted to known projects.
type jira struct {
	projects []string
	cache    *memo[string] // titles repeat on every event, the regex is the hot path
}

var (
	jiraKey   = regexp.MustCompile(`\b([A-Z][A-Z0-9]{1,9})-([1-9][0-9]*)\b`)
	jiraNoise = []string{"UTF", "SHA", "ISO", "RFC", "CVE", "MD", "AES", "TLS", "HTTP", "COVID", "GPT", "IPV"}
	anyJira   = newJira(nil)
)

func newJira(projects []string) jira {
	j := jira{projects: projects}
	j.cache = newMemo(4096, j.scan)
	return j
}

// find returns the first issue key in s, or "".
func (j jira) find(s string) string { return j.cache.get(s) }

func (j jira) scan(s string) string {
	for _, m := range jiraKey.FindAllStringSubmatch(s, -1) {
		if len(j.projects) > 0 && slices.Contains(j.projects, m[1]) ||
			len(j.projects) == 0 && !slices.Contains(jiraNoise, m[1]) {
			return m[0]
		}
	}
	return ""
}

// splitCommand returns a command line's program base name and arguments, skipping env assignments and wrappers.
func splitCommand(cmd string) (string, []string) {
	words := shellWords(cmd)
	for len(words) > 0 && (strings.Contains(words[0], "=") || slices.Contains(wrappers, words[0])) {
		words = words[1:]
	}
	if len(words) == 0 {
		return "", nil
	}
	return path.Base(words[0]), words[1:]
}

var wrappers = []string{"sudo", "exec", "command", "nohup", "time", "env"}

// Single-letter ssh options that take a value.
const sshValueFlags = "BbcDEeFIiJLlmOoPpQRSWw"

// remoteHost returns the target host of an ssh or mosh command, or "".
func remoteHost(prog string, args []string) string {
	if prog != "ssh" && prog != "mosh" {
		return ""
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			if len(a) == 2 && strings.ContainsRune(sshValueFlags, rune(a[1])) {
				i++
			}
			continue
		}
		a = strings.TrimPrefix(a, "ssh://")
		if at := strings.LastIndex(a, "@"); at >= 0 {
			a = a[at+1:]
		}
		return a
	}
	return ""
}

// shellWords splits on whitespace, honouring single and double quotes.
func shellWords(s string) []string {
	var (
		out   []string
		cur   strings.Builder
		quote rune
		in    bool
	)
	for _, r := range s {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			cur.WriteRune(r)
		case r == '\'' || r == '"':
			quote, in = r, true
		case r == ' ' || r == '\t' || r == '\n':
			if in {
				out = append(out, cur.String())
				cur.Reset()
				in = false
			}
		default:
			cur.WriteRune(r)
			in = true
		}
	}
	if in {
		out = append(out, cur.String())
	}
	return out
}
