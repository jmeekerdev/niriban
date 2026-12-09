package attrib

import (
	"slices"
	"testing"
)

func TestBrowserLabel(t *testing.T) {
	cases := []struct{ url, title, want string }{
		{"https://acme.atlassian.net/browse/PROJ-412", "[PROJ-412] Fix backups - Jira", "Jira PROJ-412"},
		{"https://acme.atlassian.net/jira/your-work", "Your work - Jira", "Jira"},
		{"https://app.slack.com/client/T1/C2", "infra-ops (Channel) - Acme - Slack", "Slack: #infra-ops"},
		{"https://app.slack.com/client/T1/D2", "* Jane Doe (DM) - Acme - Slack", "Slack: @Jane Doe"},
		{"https://app.slack.com/client/T1", "Acme - Slack", "Slack"},
		{"https://outlook.office.com/mail/inbox", "Mail - Someone - Outlook", "Email (Outlook)"},
		{"https://outlook.cloud.microsoft/calendar/view/week", "Calendar - Outlook", "Calendar (Outlook)"},
		{"https://acme.sharepoint.com/:w:/r/sites/ops/Doc.aspx", "Runbook.docx - Microsoft Word Online", "Doc: Runbook.docx"},
		{"https://acme-my.sharepoint.com/personal/x/_layouts", "", "SharePoint"},
		{"https://github.com/jmeekerdev/niriban/pull/3", "Add attribution", "GitHub: jmeekerdev/niriban"},
		{"https://github.com/notifications", "Notifications", "GitHub"},
		{"https://teams.cloud.microsoft/v2/", "Chat | Microsoft Teams", "Teams"},
		{"https://www.example.org/a/b", "Example", "Web: example.org"},
		{"chrome:", "New Tab", "Browser"},
		{"", "", "Browser"},
	}
	for _, c := range cases {
		if got := browserLabel(c.url, c.title); got != c.want {
			t.Errorf("browserLabel(%q, %q) = %q, want %q", c.url, c.title, got, c.want)
		}
	}
}

func TestMeetingName(t *testing.T) {
	cases := []struct{ title, want string }{
		{"(13) Calendar | Meeting join | Weekly ops sync | Microsoft Teams", "Weekly ops sync"},
		{"Weekly ops sync | Microsoft Teams", "Weekly ops sync"},
		{"Meeting with Jane | Microsoft Teams", "Meeting with Jane"},
		{"Microsoft Teams", ""},
		{"(13) Calendar | (External) | Microsoft Teams", ""},
		{"(13) Calendar | Meeting with Jane (External) | Microsoft Teams", "Meeting with Jane"},
		{"Meeting compact view | Meeting with Jane | Microsoft Teams", "Meeting with Jane"},
		{"Meet - abc-defg-hij", "Meet - abc-defg-hij"},
	}
	for _, c := range cases {
		if got := meetingName(c.title); got != c.want {
			t.Errorf("meetingName(%q) = %q, want %q", c.title, got, c.want)
		}
	}
	if got := callName("https://app.slack.com/client/T1/C2", "general (Channel) - Acme - Slack"); got != "Slack huddle" {
		t.Errorf("callName(slack) = %q", got)
	}
	if got := callName("https://teams.cloud.microsoft/", "Retro | Microsoft Teams"); got != "Retro" {
		t.Errorf("callName(teams) = %q", got)
	}
	for title, want := range map[string]string{"ops-alerts - Acme - Slack": "ops-alerts", "- Acme - Slack": "", "about:blank": "", "Jane Doe - Acme Corp - Slack": "Jane Doe"} {
		if got := huddleName(title); got != want {
			t.Errorf("huddleName(%q) = %q, want %q", title, got, want)
		}
	}
	if !joining("(2) Calendar | Meeting join | X | Microsoft Teams") || joining("X | Microsoft Teams") {
		t.Error("joining misclassified")
	}
}

func TestJiraKeys(t *testing.T) {
	any := newJira(nil)
	if got := any.find("UTF-8 and SHA-256 in [PROJ-412] see OPS-7"); got != "PROJ-412" {
		t.Errorf("any projects: got %q", got)
	}
	if got := any.find("CVE-2024 ISO-8601 RFC-9110"); got != "" {
		t.Errorf("noise matched: %q", got)
	}
	only := newJira([]string{"OPS"})
	if got := only.find("PROJ-412 then OPS-7"); got != "OPS-7" {
		t.Errorf("restricted: got %q", got)
	}
}

func TestCommandHost(t *testing.T) {
	cases := []struct{ cmd, prog, host string }{
		{"ssh db-03", "ssh", "db-03"},
		{"ssh -p 2222 -i ~/.ssh/k admin@db-03.corp uptime", "ssh", "db-03.corp"},
		{"TERM=xterm sudo ssh -J bastion -lroot web1", "ssh", "web1"},
		{"/usr/bin/mosh --ssh='ssh -p 2' ops@jump", "mosh", "jump"},
		{"claude --resume", "claude", ""},
		{"git status", "git", ""},
		{"", "", ""},
	}
	for _, c := range cases {
		prog, args := splitCommand(c.cmd)
		if prog != c.prog {
			t.Errorf("splitCommand(%q) prog = %q, want %q", c.cmd, prog, c.prog)
		}
		if c.host != "" && remoteHost(prog, args) != c.host {
			t.Errorf("remoteHost(%q) = %q, want %q", c.cmd, remoteHost(prog, args), c.host)
		}
	}
	if _, args := splitCommand("ssh 'quoted host'"); !slices.Equal(args, []string{"quoted host"}) {
		t.Errorf("quotes not honoured: %q", args)
	}
}
