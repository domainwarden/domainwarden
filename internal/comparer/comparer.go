// Package comparer finds what changed between two snapshots and says how
// quickly a person should look. It never says that a site was hijacked.
package comparer

import (
	"slices"

	"github.com/domainwarden/domainwarden/internal/snapshot"
)

// Level says how quickly somebody who knows the project should look.
type Level string

const (
	Urgent Level = "urgent"
	Notice Level = "notice"
	Quiet  Level = "quiet"
	// Unchecked means that a record could not be read. It is neither a change
	// nor good news.
	Unchecked Level = "could not check"
)

// Change is one difference.
type Change struct {
	Kind   snapshot.Kind `json:"kind"`
	Level  Level         `json:"level"`
	Old    []string      `json:"old"`
	New    []string      `json:"new"`
	Reason string        `json:"reason"`
}

// Compare lists the differences in a fixed order. A kind that is missing from
// old has never been seen, so there is nothing to compare it with.
func Compare(old, now snapshot.Snapshot) []Change {
	var out []Change
	for _, kind := range snapshot.Kinds {
		after, ok := now.Records[kind]
		if !ok {
			continue
		}
		if after.Error != "" {
			out = append(out, Change{Kind: kind, Level: Unchecked, Reason: after.Error})
			continue
		}
		before, ok := old.Records[kind]
		if !ok || before.Error != "" || sameSet(before.Values, after.Values) {
			continue
		}
		level, reason := judge(kind, before.Values, after.Values)
		out = append(out, Change{Kind: kind, Level: level, Old: before.Values, New: after.Values, Reason: reason})
	}
	return out
}

func judge(kind snapshot.Kind, before, after []string) (Level, string) {
	switch kind {
	case snapshot.NameServers:
		return Urgent, "whoever controls the name servers controls the whole address"
	case snapshot.StellarTOML:
		switch {
		case len(before) == 0:
			return Notice, "the file is new; it tells wallets which accounts to trust"
		case len(after) == 0:
			return Notice, "the file is gone"
		}
		return Notice, "the file changed; it tells wallets which accounts to trust"
	default:
		if len(after) == 0 {
			return Notice, "the address no longer points anywhere"
		}
		if overlaps(before, after) {
			return Quiet, "some addresses stayed the same, which is normal for large sites"
		}
		return Notice, "visitors now reach completely different computers"
	}
}

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(slices.Compact(a), slices.Compact(b))
}

func overlaps(a, b []string) bool {
	return slices.ContainsFunc(a, func(v string) bool { return slices.Contains(b, v) })
}
