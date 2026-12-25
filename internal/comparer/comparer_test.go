package comparer

import (
	"testing"

	"github.com/domainwarden/domainwarden/internal/snapshot"
)

func snap(kind snapshot.Kind, rec snapshot.Record) snapshot.Snapshot {
	return snapshot.Snapshot{Records: map[snapshot.Kind]snapshot.Record{kind: rec}}
}

func vals(v ...string) snapshot.Record { return snapshot.Record{Values: v} }

func TestCompare(t *testing.T) {
	bad := snapshot.Record{Error: "timeout"}
	for _, tt := range []struct {
		name     string
		kind     snapshot.Kind
		old, now snapshot.Record
		want     Level // empty means no change
	}{
		{"same", snapshot.NameServers, vals("a", "b"), vals("a", "b"), ""},
		{"different order", snapshot.NameServers, vals("a", "b"), vals("b", "a"), ""},
		{"new name servers", snapshot.NameServers, vals("a", "b"), vals("a", "c"), Urgent},
		{"one address moved", snapshot.Addresses, vals("1", "2"), vals("2", "3"), Quiet},
		{"all addresses moved", snapshot.Addresses, vals("1", "2"), vals("3"), Notice},
		// Seen on 25 December 2026: a host answered with other neighbours 20 minutes later.
		{"neighbours of a large host", snapshot.Addresses, vals("216.150.1.1", "216.150.16.1"), vals("216.150.1.129", "216.150.16.193"), Quiet},
		{"another host", snapshot.Addresses, vals("216.150.1.1"), vals("185.199.108.153"), Notice},
		{"neighbours with IPv6", snapshot.Addresses, vals("2606:4700::1"), vals("2606:4700:10::2"), Quiet},
		{"another host with IPv6", snapshot.Addresses, vals("2606:4700::1"), vals("2a00:1450::1"), Notice},
		{"no address left", snapshot.Addresses, vals("1"), vals(), Notice},
		{"file changed", snapshot.StellarTOML, vals("x"), vals("y"), Notice},
		{"file removed", snapshot.StellarTOML, vals("x"), vals(), Notice},
		{"failed lookup is not a change", snapshot.NameServers, vals("a"), bad, Unchecked},
		{"nothing good to compare with", snapshot.NameServers, bad, vals("a"), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := Compare(snap(tt.kind, tt.old), snap(tt.kind, tt.now))
			if tt.want == "" {
				if len(got) != 0 {
					t.Errorf("got %+v, want nothing", got)
				}
				return
			}
			if len(got) != 1 || got[0].Level != tt.want || got[0].Reason == "" {
				t.Errorf("got %+v, want %q", got, tt.want)
			}
		})
	}
}

func TestCompareIgnoresKindsSeenForTheFirstTime(t *testing.T) {
	if got := Compare(snapshot.Snapshot{}, snap(snapshot.Addresses, vals("1"))); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}
