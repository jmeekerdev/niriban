package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// rulesFile is the editable rules list; it is kept apart from config.toml, which Nix may own.
type rulesFile struct {
	Rules []Rule `toml:"rules"`
}

const rulesHeader = "# Label rules edited in niriban's web UI (Rules). They run after the rules in config.toml.\n\n"

// RulesFileFor is the editable rules file beside a config file.
func RulesFileFor(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "rules.toml")
}

// LoadRules reads the editable rules; a missing file means none.
func LoadRules(path string) ([]Rule, error) {
	var f rulesFile
	md, err := toml.DecodeFile(path, &f)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("rules %s: %w", path, err)
	}
	if undec := md.Undecoded(); len(undec) > 0 {
		return nil, fmt.Errorf("rules %s: unknown keys %v", path, undec)
	}
	return f.Rules, nil
}

// SaveRules replaces the editable rules file.
func SaveRules(path string, rules []Rule) error {
	buf := bytes.NewBufferString(rulesHeader)
	if err := toml.NewEncoder(buf).Encode(rulesFile{rules}); err != nil {
		return err
	}
	return writeFileAtomic(path, buf.Bytes(), 0o600)
}
