# Architecture

`domainwarden` remembers what a web address looked like and says what changed. This page shows how, for people who want to change it. The README has a [diagram of one check](../README.md#how-it-works).

## The parts

| Package | Main types and functions | May use the network |
|---|---|---|
| `internal/snapshot` | `Snapshot`, `Record`, `Kind`, `ParseDomain` | No |
| `internal/recorder` | `Recorder.Take`, `Resolver` | Yes, to read only |
| `internal/history` | `Store.Save`, `Store.LastGood`, `Load` | No, it uses files |
| `internal/comparer` | `Compare`, `Change`, `Level` | No |
| `internal/report` | `Text`, `JSON` | No |

```mermaid
flowchart TD
    cmd[cmd/domainwarden] --> recorder & history & comparer & report
    recorder --> snapshot
    history --> snapshot
    comparer --> snapshot
    report --> comparer
```

Everything meets in `snapshot`. The recorder does not know about history, and the comparer does not know where a snapshot came from.

## What is stored

Each reading is one JSON file, `history/<domain>/<time>.json`. An older file is never replaced. Each kind of record holds either values or an error:

| In the file | Meaning |
|---|---|
| `values` | What was seen |
| neither | We looked and there was nothing |
| `error` | We could not look. This is never a change |

`LastGood` picks the newest record without an error **for each kind**, so one reading can be compared with values from different days.

## When something fails

| What happened | Result |
|---|---|
| One public resolver does not answer | The other one is enough |
| No resolver answers | `could not check` |
| The site answers `stellar.toml` with 404 or 410 | The file does not exist |
| The site answers with another error, or a file over 100 KB | `could not check` |
| A kind was never read before | Nothing to compare, so no change is reported |

Exit codes: `0` nothing changed, `1` at least one change, `2` wrong usage or something could not be checked.

## What must stay true

- The tool says what changed, never that a site was hijacked.
- A failed lookup is neither a change nor good news.
- It reads only public records. It never scans, logs in or sends anything to a site.
- `ParseDomain` runs before a name becomes a folder name.

## Where to change things

| Task | Files |
|---|---|
| Watch another kind of record | A new `Kind` in `internal/snapshot`, a reader in `internal/recorder`, a level in `judge` in `internal/comparer` |
| Change how serious something is | `judge` in `internal/comparer/comparer.go` |
| Add a resolver | `PublicResolvers` in `internal/recorder/recorder.go` |
| Add an output format | `internal/report`, then a flag in `cmd/domainwarden/main.go` |
| Send a message somewhere | Not here. Use [alerts](https://github.com/domainwarden/alerts) |

## Before you change a rule

The sections "What must stay true" and "When something fails" describe promises to users. If your change breaks one of them, open an issue first so that we can discuss it.
