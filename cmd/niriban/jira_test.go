package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/jira"
	"github.com/jmeekerdev/niriban/internal/wm"
	"github.com/jmeekerdev/niriban/internal/wm/niri"
)

type fakeJira struct{ created []string }

func (f *fakeJira) Mine() ([]jira.Issue, error) {
	return []jira.Issue{{Key: "OPS-12", Summary: "Rotate backups", Status: "In Progress"}}, nil
}
func (f *fakeJira) Search(q string) ([]jira.Issue, error) {
	return []jira.Issue{{Key: "OPS-7", Summary: q}}, nil
}
func (f *fakeJira) Create(p, typ, s string) (jira.Issue, error) {
	f.created = append(f.created, p+"/"+typ+"/"+s)
	return jira.Issue{Key: p + "-13", Summary: s}, nil
}
func (f *fakeJira) Browse(key string) string { return "https://acme.atlassian.net/browse/" + key }

func jiraEnv() (*jiraDeps, *fakeJira, *bytes.Buffer, *[]string) {
	api, out, calls := &fakeJira{}, &bytes.Buffer{}, &[]string{}
	cfg := config.Default().Jira
	cfg.URL, cfg.DefaultProject = "https://acme.atlassian.net", "OPS"
	cfg.Launch = [][]string{{"brave", "--new-window", "{url}"}, {"foot", "-D", "{dir}"}}
	d := &jiraDeps{cfg: cfg, api: func() (jiraAPI, error) { return api, nil }, out: out,
		control: viaNiri(func() (niri.Requester, error) {
			spawned := 0 // each spawn opens a window on workspace 7 at once
			return func(req, out any) error {
				switch req {
				case "Workspaces":
					return json.Unmarshal([]byte(`{"Workspaces":[{"id":7,"idx":1,"name":null,"output":"o","is_focused":true,"active_window_id":null}]}`), out)
				case "Windows":
					var ws strings.Builder
					for i := range spawned {
						fmt.Fprintf(&ws, `{"id":%d,"workspace_id":7},`, i+100)
					}
					return json.Unmarshal([]byte(`{"Windows":[`+ws.String()+`{"id":1,"workspace_id":1}]}`), out)
				}
				b, _ := json.Marshal(req)
				*calls = append(*calls, string(b))
				if strings.Contains(string(b), "Spawn") {
					spawned++
				}
				return nil
			}, nil
		})}
	return d, api, out, calls
}

func TestJiraMineAndSearchPrintJSON(t *testing.T) {
	d, _, out, _ := jiraEnv()
	if err := jiraRun(d, []string{"mine", "-json"}); err != nil {
		t.Fatal(err)
	}
	var got []jira.Issue
	if json.Unmarshal(out.Bytes(), &got) != nil || got[0].Key != "OPS-12" {
		t.Fatalf("mine %q", out)
	}
	out.Reset()
	if err := jiraRun(d, []string{"search", "backup", "jobs"}); err != nil || !strings.Contains(out.String(), "OPS-7") || !strings.Contains(out.String(), "backup jobs") {
		t.Fatalf("search %q %v", out, err)
	}
}

func TestJiraCreateUsesDefaultProject(t *testing.T) {
	d, api, out, _ := jiraEnv()
	if err := jiraRun(d, []string{"create", "-json", "Fix", "it"}); err != nil {
		t.Fatal(err)
	}
	if err := jiraRun(d, []string{"create", "-project", "WEB", "-type", "Bug", "Broken"}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(api.created, ",") != "OPS/Task/Fix it,WEB/Bug/Broken" || !strings.Contains(out.String(), `"key":"OPS-13"`) {
		t.Fatalf("created %q out %q", api.created, out)
	}
	d.cfg.DefaultProject = ""
	if err := jiraRun(d, []string{"create", "X"}); err == nil {
		t.Fatal("create without a project accepted")
	}
	if err := jiraRun(d, []string{"create", "-project", "WEB"}); err == nil {
		t.Fatal("create without a summary accepted")
	}
}

func TestJiraOpenStartsTheTicketWorkspace(t *testing.T) {
	d, _, _, calls := jiraEnv()
	d.cfg.WorkspaceRoot = t.TempDir()
	if err := jiraRun(d, []string{"open", "ops-12"}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(d.cfg.WorkspaceRoot, "OPS-12")
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		t.Fatalf("ticket dir: %v", err)
	}
	want := []string{
		`{"Action":{"SetWorkspaceName":{"name":"OPS-12","workspace":{"Index":1}}}}`,
		`{"Action":{"FocusWorkspace":{"reference":{"Name":"OPS-12"}}}}`,
		`{"Action":{"Spawn":{"command":["brave","--new-window","https://acme.atlassian.net/browse/OPS-12"]}}}`,
		`{"Action":{"Spawn":{"command":["foot","-D","` + dir + `"]}}}`,
	}
	if !slices.Equal(*calls, want) {
		t.Fatalf("calls %q", *calls)
	}
	if err := jiraRun(d, []string{"open", "not a key"}); err == nil {
		t.Fatal("bad key accepted")
	}
}

func TestJiraStatusAndDisabled(t *testing.T) {
	d, _, out, _ := jiraEnv()
	if err := jiraRun(d, []string{"status"}); err != nil || strings.TrimSpace(out.String()) != `{"enabled":true,"default_project":"OPS"}` {
		t.Fatalf("status %q %v", out, err)
	}
	d.cfg.URL = ""
	out.Reset()
	if err := jiraRun(d, []string{"status"}); err != nil || !strings.Contains(out.String(), `"enabled":false`) {
		t.Fatalf("disabled status %q %v", out, err)
	}
	if err := jiraRun(d, []string{"mine"}); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("mine while disabled: %v", err)
	}
}

// viaNiri drives `jira open` through a fake niri socket.
func viaNiri(req func() (niri.Requester, error)) func() (wm.Control, error) {
	return func() (wm.Control, error) {
		r, err := req()
		if err != nil {
			return nil, err
		}
		return niri.WithRequester(r), nil
	}
}

// fakeWM is a niri with one output whose workspace 7 keeps its name and windows across opens.
type fakeWM struct {
	name    string
	windows []uint64
	next    uint64
	spawned []string
}

func (f *fakeWM) requester() (niri.Requester, error) {
	return func(req, out any) error {
		switch req {
		case "Workspaces":
			name, _ := json.Marshal(f.name)
			if f.name == "" {
				name = []byte("null")
			}
			return json.Unmarshal([]byte(`{"Workspaces":[{"id":7,"idx":1,"name":`+string(name)+`,"output":"o","is_focused":true,"active_window_id":null}]}`), out)
		case "Windows":
			list := []map[string]any{}
			for _, id := range f.windows {
				list = append(list, map[string]any{"id": id, "workspace_id": 7})
			}
			b, _ := json.Marshal(map[string]any{"Windows": list})
			return json.Unmarshal(b, out)
		}
		var a struct {
			Action struct {
				SetWorkspaceName *struct{ Name string }
				Spawn            *struct{ Command []string }
			}
		}
		b, _ := json.Marshal(req)
		json.Unmarshal(b, &a)
		if n := a.Action.SetWorkspaceName; n != nil {
			f.name = n.Name
		}
		if sp := a.Action.Spawn; sp != nil {
			f.next++
			f.windows = append(f.windows, f.next)
			f.spawned = append(f.spawned, sp.Command[0])
		}
		return nil
	}, nil
}

// The record of which window each launch command opened survives between `jira open` runs.
func TestJiraOpenRelaunchesOnlyClosedWindows(t *testing.T) {
	d, _, _, _ := jiraEnv()
	d.cfg.WorkspaceRoot, d.state = t.TempDir(), t.TempDir()
	fake := &fakeWM{}
	d.control = viaNiri(fake.requester)
	if err := jiraRun(d, []string{"open", "OPS-12"}); err != nil {
		t.Fatal(err)
	}
	fake.windows = slices.DeleteFunc(fake.windows, func(id uint64) bool { return id == 2 }) // close the terminal
	if err := jiraRun(d, []string{"open", "OPS-12"}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"brave", "foot", "foot"}; !slices.Equal(fake.spawned, want) {
		t.Fatalf("spawned %q, want %q", fake.spawned, want)
	}
}

func spawns(calls []string) []string {
	var out []string
	for _, c := range calls {
		if strings.Contains(c, "Spawn") {
			out = append(out, c)
		}
	}
	return out
}

func TestJiraOpenUsesTheMatchingTemplate(t *testing.T) {
	d, _, _, calls := jiraEnv()
	d.cfg.WorkspaceRoot, d.templates = t.TempDir(), t.TempDir()
	config.SaveTemplate(d.templates, config.Template{ID: "ops", Name: "Ops", Projects: []string{"OPS"}, Launch: [][]string{{"foot", "ssh", "{key}"}}})
	config.SaveTemplate(d.templates, config.Template{ID: "plain", Name: "Plain", Launch: [][]string{{"alacritty"}}})
	if err := jiraRun(d, []string{"open", "OPS-12"}); err != nil {
		t.Fatal(err)
	}
	if got := spawns(*calls); len(got) != 1 || !strings.Contains(got[0], `["foot","ssh","OPS-12"]`) {
		t.Fatalf("matched template: %q", got)
	}
	*calls = nil
	if err := jiraRun(d, []string{"open", "-template", "plain", "WEB-3"}); err != nil {
		t.Fatal(err)
	}
	if got := spawns(*calls); len(got) != 1 || !strings.Contains(got[0], `["alacritty"]`) {
		t.Fatalf("chosen template: %q", got)
	}
	*calls = nil
	if err := jiraRun(d, []string{"open", "INFRA-3"}); err != nil {
		t.Fatal(err)
	}
	if got := spawns(*calls); len(got) != 2 {
		t.Fatalf("no match should use jira.launch: %q", got)
	}
	if err := jiraRun(d, []string{"open", "-template", "nope", "INFRA-4"}); err == nil {
		t.Fatal("unknown template accepted")
	}
}
