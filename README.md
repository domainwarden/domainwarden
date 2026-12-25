# domainwarden

**Notices when the web address of a Stellar project changes in a way that could mean it was hijacked.**

[![CI](https://github.com/domainwarden/domainwarden/actions/workflows/ci.yml/badge.svg)](https://github.com/domainwarden/domainwarden/actions/workflows/ci.yml) [![Malware check](https://github.com/domainwarden/domainwarden/actions/workflows/malware.yml/badge.svg)](https://github.com/domainwarden/domainwarden/actions/workflows/malware.yml) ![Status](https://img.shields.io/badge/status-early%20version-yellow.svg) [![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

> **Status:** the first version checks domains from the command line and remembers earlier readings. It does not watch certificates yet. Ten addresses are checked every six hours, and the results are online at **[domainwarden.github.io/web](https://domainwarden.github.io/web/)**. The [alerts](https://github.com/domainwarden/alerts) are built but not running anywhere.

## Contents

[Problem](#the-problem) · [Solution](#the-solution) · [Quick start](#quick-start) · [What it watches](#what-it-watches) · [How it works](#how-it-works) · [Roadmap](#roadmap) · [Contributing](#contributing)

## The problem

A project can have a perfect contract and still lose its users' money. If an attacker takes over the project's web address, visitors type the correct name, see the usual page, and approve a payment to the attacker.

In October 2026 about a dozen crypto sites were hijacked this way, with [about $138,000 traced](https://guardian.security/blog/defi-dns-hijack-prevention/). We found no Stellar project among the reported victims. We want the warning system to exist before there is one.

Stellar has an extra reason to care. Projects publish a file called [`stellar.toml`](https://developers.stellar.org/docs/tokens/publishing-asset-info) at their web address. Wallets read it to learn which accounts and services belong to the project. Whoever controls the address controls that file.

## The solution

`domainwarden` saves what a project's address looks like on a normal day, looks again when you run it, and reports what changed. Every change shows the old value and the new one.

It does not claim that a site was hacked. Projects change their settings for good reasons all the time. The job is to make sure that somebody who knows the project looks quickly.

## Who it is for

| Person | Question it answers |
|---|---|
| Project team | Did our own web address change, and was it us? |
| Wallet | Did a site we link to change hands or change its `stellar.toml`? |
| Security researcher | What did this address look like before the incident? |

## Quick start

You need [Go](https://go.dev/dl/) 1.25 or newer. No account or key is needed.

```bash
git clone https://github.com/domainwarden/domainwarden
cd domainwarden
go run ./cmd/domainwarden check --sample
```

`--sample` shows an invented change, offline:

```text
example.org (checked 2026-12-02 08:00 UTC)
  urgent: name servers
    whoever controls the name servers controls the whole address
    before  ns1.example-host.net, ns2.example-host.net
    now     ns1.unknown-host.example, ns2.unknown-host.example
  notice: addresses
    visitors now reach completely different computers
    before  192.0.2.10, 192.0.2.11
    now     203.0.113.77
  could not check: stellar.toml
    the site answered 503 Service Unavailable
```

To watch real domains, run this today and again tomorrow:

```bash
go run ./cmd/domainwarden check --list domains.txt
```

### Commands

| Command | What it does |
|---|---|
| `domainwarden check <domain>...` | Reads each domain, compares it with the last good reading and saves it |
| `domainwarden check --list domains.txt` | The same, for every domain in a file |
| `domainwarden compare <old.json> <new.json>` | Compares two saved snapshots, offline |

Add `--json` for output another program can read. `--dir` chooses where snapshots are kept; the default is `history/`. Flags go before domain names.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | Finished; nothing changed |
| 1 | At least one change was found |
| 2 | Wrong usage, or something could not be checked |

## What it watches

| Record | Why it matters |
|---|---|
| Name servers | Whoever controls them controls everything else |
| Address records | They decide which computer visitors reach |
| `stellar.toml` | It tells wallets which accounts to trust |

Certificates are planned: a new one from an unusual issuer can be an early sign.

## How it works

```mermaid
sequenceDiagram
    participant S as You
    participant R as recorder
    participant H as history
    participant C as comparer
    S->>R: check example.org
    R->>R: read public records
    H->>C: last good reading
    R->>C: current reading
    R->>H: save what was seen
    alt nothing changed
        C-->>S: no change
    else something changed
        C-->>S: old value, new value, level
    end
```

| Part | Job | Input | Output |
|---|---|---|---|
| `recorder` | Read public records for one address | Web address | A dated snapshot |
| `history` | Keep snapshots as files | Snapshot | The last good reading |
| `comparer` | Find changes, without using the network | Two snapshots | A list of changes with a level |
| `report` | Print the answer | Changes | Text or JSON |

### Decisions and why

- **Compare with the last *good* reading.** If a change happens while a lookup is failing, comparing only with the latest reading would miss it. A test covers this.
- **Compare with the project's own past.** There is no universal "correct" setting, so the last known good state is the most useful reference.
- **Rank changes.** New name servers deserve a call today. A renewed certificate usually does not. If everything is urgent, people stop reading.
- **Ask more than one resolver.** Large sites give different answers in different places. A single answer would cause false alarms.
- **Neighbouring addresses are a quiet change.** Large hosts give out different addresses from one block every few minutes. The price is that a move inside one host is not reported loudly. The name servers and `stellar.toml` still are.
- **A failed lookup is not a change.** It is reported as "could not check".

## What works and what does not

| Works now | Not yet |
|---|---|
| Name servers, addresses and `stellar.toml` | Certificates |
| Three levels: urgent, notice, quiet | Comparing `stellar.toml` field by field |
| History on your own computer | A ready-made schedule for your own project |
| Text and JSON output, which [alerts](https://github.com/domainwarden/alerts) can read | Watching mail records |

## Project structure

```text
cmd/domainwarden/     command line and exit codes
internal/snapshot/    what a reading looks like
internal/recorder/    reads public records
internal/history/     saves and loads readings
internal/comparer/    finds changes and gives each a level (no network)
internal/report/      text and JSON
internal/sample/      an invented change
domains.txt           example list of domains
```

The code uses only Go's standard library.

[docs/architecture.md](docs/architecture.md) explains how the parts work together, what happens when something fails, and which files to change for common tasks.

## Tests

```bash
go vet ./...
go test -race ./...
```

Tests use fake name servers and a local web server. On `main`, GitHub also reads the real records of `stellar.org`.

## Roadmap

| Stage | Work |
|---|---|
| 1. One address (done) | Name servers, addresses and `stellar.toml`, before and after |
| 2. Stellar records | Compare `stellar.toml` field by field |
| 3. Certificates | Watch public certificate logs |
| 4. Keep watch | Schedule and [alerts](https://github.com/domainwarden/alerts) |
| 5. For everyone | [Public change log](https://github.com/domainwarden/web) |

## If we see something serious

We contact the project first. We do not announce a possible attack in public before the project has had a chance to check, unless visitors are clearly in danger right now. A wrong public alarm can also hurt people.

## Similar work

[stellar-toml-lint](https://github.com/anchor-tools/stellar-toml-lint) checks whether one `stellar.toml` file is written correctly. `domainwarden` watches for change over time across the whole address.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. In short: pick an open issue, say you are taking it, keep the pull request to that one issue, and include a test.

We plan to apply to the [Stellar Wave on Drips](https://www.drips.network/wave/stellar), where contributors earn points for finished issues. **This repository is not listed there yet.** Until it is, contributions are welcome but earn no Drips points.

## Security

Please do not open a public issue about a security problem. [SECURITY.md](SECURITY.md) explains what to do.

## Related projects

This is one of six open-source projects that help people check whether the Stellar software they depend on is safe. Each one works alone.

| Project | Problem it looks at |
|---|---|
| [impostorwatch](https://github.com/impostorwatch/impostorwatch) | Fake packages that imitate official ones |
| [auditmatch](https://github.com/auditmatch/auditmatch) | Audited code that changed after the audit |
| [forkready](https://github.com/forkready/forkready) | Apps that break when the network upgrades |
| [ledgersentry](https://github.com/ledgersentry/ledgersentry) | Ledger data that no longer adds up |
| [contractcontact](https://github.com/contractcontact/contractcontact) | Contracts with no way to reach their owner |

## License

[Apache License 2.0](LICENSE)
