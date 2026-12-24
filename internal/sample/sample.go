// Package sample holds two invented snapshots, so that a new contributor can
// see a change without a network.
package sample

import (
	"embed"
	"encoding/json"

	"github.com/domainwarden/domainwarden/internal/snapshot"
)

//go:embed data
var files embed.FS

// Load returns the snapshots from before and after the change.
func Load() (before, after snapshot.Snapshot, err error) {
	for name, into := range map[string]*snapshot.Snapshot{"before": &before, "after": &after} {
		data, err := files.ReadFile("data/" + name + ".json")
		if err != nil {
			return before, after, err
		}
		if err := json.Unmarshal(data, into); err != nil {
			return before, after, err
		}
	}
	return before, after, nil
}
