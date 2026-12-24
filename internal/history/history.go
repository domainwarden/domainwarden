// Package history keeps snapshots as small files, one folder for each domain.
package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/domainwarden/domainwarden/internal/snapshot"
)

// Store is a folder of snapshots.
type Store struct{ Dir string }

// nameFormat sorts by time and works as a file name on every system.
const nameFormat = "20060102T150405Z"

// Save writes one snapshot. It never replaces an older one.
func (s Store) Save(snap snapshot.Snapshot) error {
	dir := filepath.Join(s.Dir, snap.Domain)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, snap.TakenAt.UTC().Format(nameFormat)+".json")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	return errors.Join(err, f.Close())
}

// LastGood returns, for each kind, the newest record that was read without an
// error. Comparing only with the newest snapshot would hide a change that
// happened while a lookup was failing. It returns false for an unknown domain.
func (s Store) LastGood(domain string) (snapshot.Snapshot, bool, error) {
	good := snapshot.Snapshot{Domain: domain, Records: map[snapshot.Kind]snapshot.Record{}}
	entries, err := os.ReadDir(filepath.Join(s.Dir, domain))
	if errors.Is(err, fs.ErrNotExist) {
		return good, false, nil
	}
	if err != nil {
		return good, false, err
	}
	slices.Reverse(entries) // ReadDir sorts by name, so this puts the newest first
	found := false
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		snap, err := Load(filepath.Join(s.Dir, domain, e.Name()))
		if err != nil {
			return good, false, err
		}
		if !found {
			good.TakenAt, found = snap.TakenAt, true
		}
		for kind, rec := range snap.Records {
			if _, have := good.Records[kind]; !have && rec.Error == "" {
				good.Records[kind] = rec
			}
		}
		if len(good.Records) == len(snapshot.Kinds) {
			break
		}
	}
	return good, found, nil
}

// Load reads one snapshot file.
func Load(path string) (snapshot.Snapshot, error) {
	var snap snapshot.Snapshot
	data, err := os.ReadFile(path)
	if err != nil {
		return snap, err
	}
	if err := json.Unmarshal(data, &snap); err != nil {
		return snap, fmt.Errorf("%s: %w", path, err)
	}
	if _, err := snapshot.ParseDomain(snap.Domain); err != nil {
		return snap, fmt.Errorf("%s: %w", path, err)
	}
	return snap, nil
}
