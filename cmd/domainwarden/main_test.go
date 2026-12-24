package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/domainwarden/domainwarden/internal/snapshot"
)

// script gives one prepared set of name servers for each visit.
type script struct {
	visits []snapshot.Record
	n      int
}

func (s *script) Take(_ context.Context, domain string) snapshot.Snapshot {
	rec := s.visits[s.n]
	s.n++
	return snapshot.Snapshot{
		Domain: domain, TakenAt: time.Date(2026, 12, s.n, 0, 0, 0, 0, time.UTC),
		Records: map[snapshot.Kind]snapshot.Record{snapshot.NameServers: rec},
	}
}

func exec(taker Taker, args ...string) (int, string) {
	var out, errOut bytes.Buffer
	code := run(context.Background(), args, taker, &out, &errOut)
	return code, out.String()
}

// A change that happens while a lookup is failing must still be found, by
// comparing with the last good reading and not only with the last one.
func TestChangeIsFoundAfterAFailedLookup(t *testing.T) {
	dir := t.TempDir()
	s := &script{visits: []snapshot.Record{
		{Values: []string{"ns1.good.net"}},
		{Error: "timeout"},
		{Values: []string{"ns1.other.net"}},
		{Values: []string{"ns1.other.net"}},
	}}
	for i, want := range []struct {
		code int
		text string
	}{{0, "first visit"}, {2, "could not check"}, {1, "urgent"}, {0, "no change"}} {
		code, out := exec(s, "check", "--dir", dir, "example.org")
		if code != want.code || !strings.Contains(out, want.text) {
			t.Errorf("visit %d: exit %d, want %d\n%s", i+1, code, want.code, out)
		}
	}
}

func TestSample(t *testing.T) {
	if code, out := exec(nil, "check", "--sample", "--json"); code != 1 || !strings.Contains(out, `"urgent"`) {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestWrongUsage(t *testing.T) {
	list := filepath.Join(t.TempDir(), "list.txt")
	if err := os.WriteFile(list, []byte("# only a comment\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{}, {"nonsense"}, {"check"}, {"check", "--sample", "example.org"}, {"check", "https://example.org"},
		{"check", "../../etc"}, {"check", "--list", list}, {"compare", "one.json"}, {"compare", "a.json", "b.json"},
	} {
		if code, _ := exec(&script{}, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}
