package tasks

import (
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/jira"
)

// jiraTTL bounds how often the board asks Jira for your tickets.
const jiraTTL = 2 * time.Minute

// FromConfig is Jira, when configured, then each local task file.
func FromConfig(cfg config.Config) Sources {
	var out Sources
	if j := cfg.Jira; j.Enabled() {
		connect := func() (*jira.Client, error) {
			tok, err := j.Token()
			return jira.New(j.URL, j.Email, tok), err
		}
		out = append(out, Cache(Jira{Site: j.URL, Connect: connect, FinishOnDone: j.FinishOnDone}, jiraTTL, time.Now))
	}
	for _, p := range cfg.Tasks.Paths() {
		out = append(out, NewFile(p, cfg.Tasks.FinishOnDone, time.Now))
	}
	return out
}
