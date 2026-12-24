// Command domainwarden notices when the web address of a project changes.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/domainwarden/domainwarden/internal/comparer"
	"github.com/domainwarden/domainwarden/internal/history"
	"github.com/domainwarden/domainwarden/internal/recorder"
	"github.com/domainwarden/domainwarden/internal/report"
	"github.com/domainwarden/domainwarden/internal/sample"
	"github.com/domainwarden/domainwarden/internal/snapshot"
)

const usage = `domainwarden notices when the web address of a project changes.

Usage:
  domainwarden check [--dir DIR] [--list FILE] [--json] [domain...]
      read each domain now, compare it with the last good reading, and save it
  domainwarden check --sample [--json]
      show an invented change, offline
  domainwarden compare [--json] <old.json> <new.json>
      compare two saved snapshots, offline

Flags go before domain names.
  --dir   folder for saved snapshots (default "history")
  --list  file with one domain on each line; # starts a comment

Exit codes:
  0  finished, nothing changed
  1  at least one change was found
  2  wrong usage, or something could not be checked
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	rec := recorder.Recorder{
		Resolvers: recorder.PublicResolvers(),
		HTTP:      &http.Client{Timeout: 20 * time.Second},
		Now:       time.Now,
	}
	os.Exit(run(ctx, os.Args[1:], rec, os.Stdout, os.Stderr))
}

// Taker takes a snapshot. Tests replace it.
type Taker interface {
	Take(ctx context.Context, domain string) snapshot.Snapshot
}

func run(ctx context.Context, args []string, taker Taker, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintln(stderr, err)
		return 2
	}
	wrong := func() int {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if len(args) == 0 {
		return wrong()
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	asJSON := flags.Bool("json", false, "print JSON")

	var results []report.Result
	switch args[0] {
	case "check":
		dir := flags.String("dir", "history", "folder for snapshots")
		listFile := flags.String("list", "", "file with domains")
		useSample := flags.Bool("sample", false, "use saved data")
		if err := flags.Parse(args[1:]); err != nil {
			return 2
		}
		names := flags.Args()
		if *listFile != "" {
			more, err := readList(*listFile)
			if err != nil {
				return fail(err)
			}
			names = append(names, more...)
		}
		if *useSample == (len(names) > 0) {
			return wrong()
		}
		if *useSample {
			before, after, err := sample.Load()
			if err != nil {
				return fail(err)
			}
			results = append(results, compare(before, after))
			break
		}
		// Every name is checked before the first lookup, so that a typing
		// mistake does not leave the work half done.
		domains := make([]string, len(names))
		for i, name := range names {
			d, err := snapshot.ParseDomain(name)
			if err != nil {
				return fail(fmt.Errorf("%q: %w", name, err))
			}
			domains[i] = d
		}
		store := history.Store{Dir: *dir}
		for _, d := range domains {
			r, err := checkOne(ctx, store, taker, d)
			if err != nil {
				return fail(err)
			}
			results = append(results, r)
		}

	case "compare":
		if err := flags.Parse(args[1:]); err != nil {
			return 2
		}
		if flags.NArg() != 2 {
			return wrong()
		}
		before, err := history.Load(flags.Arg(0))
		if err != nil {
			return fail(err)
		}
		after, err := history.Load(flags.Arg(1))
		if err != nil {
			return fail(err)
		}
		if before.Domain != after.Domain {
			return fail(fmt.Errorf("the snapshots are for different domains: %s and %s", before.Domain, after.Domain))
		}
		results = append(results, compare(before, after))

	default:
		return wrong()
	}

	print := report.Text
	if *asJSON {
		print = report.JSON
	}
	if err := print(stdout, results); err != nil {
		return fail(err)
	}
	return exitCode(results)
}

func checkOne(ctx context.Context, store history.Store, taker Taker, domain string) (report.Result, error) {
	before, known, err := store.LastGood(domain)
	if err != nil {
		return report.Result{}, err
	}
	now := taker.Take(ctx, domain)
	if err := store.Save(now); err != nil {
		return report.Result{}, err
	}
	r := compare(before, now)
	r.FirstVisit = !known
	return r, nil
}

func compare(before, after snapshot.Snapshot) report.Result {
	return report.Result{Domain: after.Domain, CheckedAt: after.TakenAt, Changes: comparer.Compare(before, after)}
}

func readList(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for line := range strings.Lines(string(data)) {
		name, _, _ := strings.Cut(line, "#")
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, name)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no domains found", path)
	}
	return out, nil
}

// exitCode lets a scheduled job react. A change outranks a failed check.
func exitCode(results []report.Result) int {
	code := 0
	for _, r := range results {
		for _, c := range r.Changes {
			if c.Level != comparer.Unchecked {
				return 1
			}
			code = 2
		}
	}
	return code
}
