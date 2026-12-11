package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTemplatesRoundTripAndSortByID(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "templates")
	db := Template{ID: "db", Name: "DB maintenance", Projects: []string{"OPS"}, Launch: [][]string{{"foot", "ssh", "db"}}}
	web := Template{ID: "web", Name: "Web", KeyRegex: "^WEB-", Launch: [][]string{{"brave", "{url}"}}}
	for _, tpl := range []Template{web, db} {
		if err := SaveTemplate(dir, tpl); err != nil {
			t.Fatal(err)
		}
	}
	got, err := LoadTemplates(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []Template{db, web}) {
		t.Fatalf("got %+v", got)
	}
}

func TestLoadTemplatesKeepsGoodFilesBesideBadOnes(t *testing.T) {
	dir := t.TempDir()
	SaveTemplate(dir, Template{ID: "ok", Name: "OK", Launch: [][]string{{"foot"}}})
	os.WriteFile(filepath.Join(dir, "bad.toml"), []byte("nmae = 1\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not a template"), 0o600)
	got, err := LoadTemplates(dir)
	if len(got) != 1 || got[0].ID != "ok" {
		t.Fatalf("got %+v", got)
	}
	if err == nil || !strings.Contains(err.Error(), "bad.toml") {
		t.Fatalf("want an error naming bad.toml, got %v", err)
	}
}

func TestLoadTemplatesMissingDirIsEmpty(t *testing.T) {
	got, err := LoadTemplates(filepath.Join(t.TempDir(), "none"))
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestTemplateValidation(t *testing.T) {
	ok := Template{ID: "db-ops_2", Name: "x", Launch: [][]string{{"foot"}}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]Template{
		"id path":      {ID: "../x", Name: "x", Launch: [][]string{{"foot"}}},
		"id empty":     {Name: "x", Launch: [][]string{{"foot"}}},
		"no launch":    {ID: "a", Name: "x"},
		"empty argv":   {ID: "a", Name: "x", Launch: [][]string{{}}},
		"bad regex":    {ID: "a", Name: "x", KeyRegex: "(", Launch: [][]string{{"foot"}}},
		"bad project":  {ID: "a", Name: "x", Projects: []string{"ops"}, Launch: [][]string{{"foot"}}},
		"blank name":   {ID: "a", Name: " ", Launch: [][]string{{"foot"}}},
		"blank argv 0": {ID: "a", Name: "x", Launch: [][]string{{""}}},
	} {
		if bad.Validate() == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if SaveTemplate(t.TempDir(), Template{ID: "../x", Name: "x", Launch: [][]string{{"foot"}}}) == nil {
		t.Fatal("SaveTemplate must refuse an invalid template")
	}
}

func TestDeleteTemplate(t *testing.T) {
	dir := t.TempDir()
	SaveTemplate(dir, Template{ID: "a", Name: "A", Launch: [][]string{{"foot"}}})
	if err := DeleteTemplate(dir, "a"); err != nil {
		t.Fatal(err)
	}
	if got, _ := LoadTemplates(dir); len(got) != 0 {
		t.Fatalf("still there: %+v", got)
	}
	if DeleteTemplate(dir, "../config") == nil {
		t.Fatal("must refuse a path")
	}
}

func TestPickTemplatePrefersKeyRegexThenProjectThenID(t *testing.T) {
	ts := []Template{
		{ID: "a-ops", Projects: []string{"OPS"}},
		{ID: "b-ops", Projects: []string{"OPS"}},
		{ID: "db", KeyRegex: "^OPS-1\\d$"},
		{ID: "web", Projects: []string{"WEB"}},
	}
	for key, want := range map[string]string{"OPS-12": "db", "OPS-200": "a-ops", "WEB-1": "web", "INFRA-3": ""} {
		id := ""
		if got := PickTemplate(ts, key); got != nil {
			id = got.ID
		}
		if id != want {
			t.Errorf("%s: got %q want %q", key, id, want)
		}
	}
}

func TestJiraFillUsesAnyLaunchList(t *testing.T) {
	j := Jira{WorkspaceRoot: "/w"}
	got := j.Fill([][]string{{"foot", "-D", "{dir}"}, {"x", "{ai_user}"}}, "OPS-1", "u")
	if !reflect.DeepEqual(got, [][]string{{"foot", "-D", "/w/OPS-1"}}) {
		t.Fatalf("got %v", got)
	}
}
