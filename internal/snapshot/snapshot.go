// Package snapshot describes what a web address looked like at one moment.
package snapshot

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

// Kind names one thing that is watched.
type Kind string

const (
	NameServers Kind = "name servers"
	Addresses   Kind = "addresses"
	StellarTOML Kind = "stellar.toml"
)

// Kinds lists everything that is watched, in the order it is reported.
var Kinds = []Kind{NameServers, Addresses, StellarTOML}

// Record is what was seen for one kind. Either Values or Error is set. An
// empty Values without an Error means that we looked and there was nothing.
type Record struct {
	Values []string `json:"values,omitempty"`
	// Error says why the record could not be read. It is never a change.
	Error string `json:"error,omitempty"`
}

// Snapshot is everything that was seen for one domain at one time.
type Snapshot struct {
	Domain  string          `json:"domain"`
	TakenAt time.Time       `json:"taken_at"`
	Records map[Kind]Record `json:"records"`
}

var domainPattern = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,61}[a-z0-9]$`)

// ParseDomain accepts a plain domain name. It refuses links and paths, because
// the name is also used as a folder name.
func ParseDomain(s string) (string, error) {
	d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	if len(d) > 253 || !domainPattern.MatchString(d) {
		return "", errors.New("not a domain name (write it like example.org, without https://)")
	}
	return d, nil
}
