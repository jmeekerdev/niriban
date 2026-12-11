package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// Template is what a ticket's workspace opens; it lives in templates/<ID>.toml.
type Template struct {
	ID          string     `toml:"-" json:"id"`
	Name        string     `toml:"name" json:"name"`
	Description string     `toml:"description,omitempty" json:"description"`
	Projects    []string   `toml:"projects,omitempty" json:"projects"`   // Jira project keys that use it
	KeyRegex    string     `toml:"key_regex,omitempty" json:"key_regex"` // tickets whose key matches use it
	Launch      [][]string `toml:"launch" json:"launch"`                 // like jira.launch, with the same placeholders
}

const templateHeader = "# A ticket workspace template, edited in niriban's web UI (Templates).\n# launch placeholders: {key} {url} {dir} {ai_user}\n\n"

var templateID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// Validate reports the first problem that would stop the template from opening.
func (t Template) Validate() error {
	switch {
	case !templateID.MatchString(t.ID):
		return fmt.Errorf("template id %q: use lowercase letters, digits, - and _", t.ID)
	case strings.TrimSpace(t.Name) == "":
		return errors.New("template needs a name")
	case len(t.Launch) == 0:
		return errors.New("template needs at least one launch command")
	case slices.ContainsFunc(t.Launch, func(a []string) bool { return len(a) == 0 || strings.TrimSpace(a[0]) == "" }):
		return errors.New("template launch commands must not be empty")
	}
	for _, p := range t.Projects {
		if !jiraProject.MatchString(p) {
			return fmt.Errorf("template project %q: use a project key like OPS", p)
		}
	}
	if _, err := regexp.Compile(t.KeyRegex); err != nil {
		return fmt.Errorf("template key_regex: %w", err)
	}
	return nil
}

// score is how specifically the template claims a ticket key: 2 by key_regex, 1 by project, 0 not at all.
func (t Template) score(key string) int {
	if t.KeyRegex != "" {
		if re, err := regexp.Compile(t.KeyRegex); err == nil && re.MatchString(key) {
			return 2
		}
	}
	project, _, _ := strings.Cut(key, "-")
	if slices.Contains(t.Projects, project) {
		return 1
	}
	return 0
}

// PickTemplate is the template that claims key most specifically, the first by ID on a tie; nil if none.
func PickTemplate(ts []Template, key string) *Template {
	var best *Template
	top := 0
	for i := range ts {
		if s := ts[i].score(key); s > top {
			best, top = &ts[i], s
		}
	}
	return best
}

// LoadTemplates reads every *.toml in dir, sorted by ID; bad files are skipped and named in the error.
func LoadTemplates(dir string) ([]Template, error) {
	paths, _ := filepath.Glob(filepath.Join(dir, "*.toml"))
	slices.Sort(paths)
	var out []Template
	var errs []error
	for _, p := range paths {
		t, err := loadTemplate(p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, t)
	}
	return out, errors.Join(errs...)
}

func loadTemplate(path string) (Template, error) {
	var t Template
	md, err := toml.DecodeFile(path, &t)
	if err == nil && len(md.Undecoded()) > 0 {
		err = fmt.Errorf("unknown keys %v", md.Undecoded())
	}
	if err == nil {
		t.ID = strings.TrimSuffix(filepath.Base(path), ".toml")
		err = t.Validate()
	}
	if err != nil {
		return Template{}, fmt.Errorf("template %s: %w", path, err)
	}
	return t, nil
}

// SaveTemplate writes templates/<ID>.toml, replacing any file of that ID.
func SaveTemplate(dir string, t Template) error {
	if err := t.Validate(); err != nil {
		return err
	}
	buf := bytes.NewBufferString(templateHeader)
	if err := toml.NewEncoder(buf).Encode(t); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, t.ID+".toml"), buf.Bytes(), 0o600)
}

// DeleteTemplate removes templates/<id>.toml; a missing file is fine.
func DeleteTemplate(dir, id string) error {
	if !templateID.MatchString(id) {
		return fmt.Errorf("template id %q is not valid", id)
	}
	err := os.Remove(filepath.Join(dir, id+".toml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
