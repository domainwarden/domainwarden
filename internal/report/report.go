// Package report prints results for people or for other programs.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/domainwarden/domainwarden/internal/comparer"
)

// Result is what was found for one domain.
type Result struct {
	Domain    string    `json:"domain"`
	CheckedAt time.Time `json:"checked_at"`
	// FirstVisit is true when there was nothing to compare with.
	FirstVisit bool              `json:"first_visit"`
	Changes    []comparer.Change `json:"changes"`
}

// Text prints results for a person.
func Text(w io.Writer, results []Result) error {
	var b strings.Builder
	for _, r := range results {
		fmt.Fprintf(&b, "%s (checked %s)\n", r.Domain, r.CheckedAt.Format("2006-01-02 15:04 MST"))
		switch {
		case r.FirstVisit:
			b.WriteString("  first visit: saved for next time\n")
		case len(r.Changes) == 0:
			b.WriteString("  no change\n")
		}
		for _, c := range r.Changes {
			fmt.Fprintf(&b, "  %s: %s\n    %s\n", c.Level, c.Kind, c.Reason)
			if c.Level != comparer.Unchecked {
				fmt.Fprintf(&b, "    before  %s\n    now     %s\n", list(c.Old), list(c.New))
			}
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func list(values []string) string {
	if len(values) == 0 {
		return "(nothing)"
	}
	return strings.Join(values, ", ")
}

// JSON prints results for another program. Empty lists are [], not null.
func JSON(w io.Writer, results []Result) error {
	out := make([]Result, len(results))
	copy(out, results)
	for i := range out {
		if out[i].Changes == nil {
			out[i].Changes = []comparer.Change{}
		}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
