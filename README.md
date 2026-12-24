# domainwarden

**Notices when the web address of a Stellar project changes in a way that could mean it was hijacked.**

![Status](https://img.shields.io/badge/status-design%20stage-orange.svg) [![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

> **Status:** design stage. There is no working code yet. This page describes what we are building and what the first version must do.

## Contents

[Problem](#the-problem) · [Solution](#the-solution) · [What it watches](#what-it-will-watch) · [How it will work](#how-it-will-work) · [Try it by hand](#try-the-idea-by-hand) · [Roadmap](#roadmap) · [Contributing](#contributing)

## The problem

A project can have a perfect contract and still lose its users' money. If an attacker takes over the project's web address, visitors type the correct name, see the usual page, and approve a payment to the attacker.

In October 2026 about a dozen crypto sites were hijacked this way, with [about $138,000 traced](https://guardian.security/blog/defi-dns-hijack-prevention/). We found no Stellar project among the reported victims. We want the warning system to exist before there is one.

Stellar has an extra reason to care. Projects publish a file called [`stellar.toml`](https://developers.stellar.org/docs/tokens/publishing-asset-info) at their web address. Wallets read it to learn which accounts and services belong to the project. Whoever controls the address controls that file.

## The solution

`domainwarden` will save what a project's address looks like on a normal day, look again regularly, and report what changed. Every report will show the old value, the new value and when each was seen.

It will not claim that a site was hacked. Projects change their settings for good reasons all the time. The job is to make sure that somebody who knows the project looks quickly.

## What it will watch

| Record | Why it matters |
|---|---|
| Name servers | Whoever controls them controls everything else |
| Address records | They decide which computer visitors reach |
| Certificates | A new one from an unusual issuer can be an early sign |
| `stellar.toml` | It tells wallets which accounts to trust |

## How it will work

```mermaid
sequenceDiagram
    participant S as Schedule
    participant R as recorder
    participant H as history
    participant C as comparer
    participant P as Project contact
    S->>R: check example.org
    R->>R: read public records
    R->>H: save what was seen
    H->>C: previous and current
    alt nothing changed
        C-->>S: done
    else something changed
        C->>P: old value, new value, time
    end
```

| Part | Job | Input | Output |
|---|---|---|---|
| `recorder` | Read public records for one address | Web address | A dated snapshot |
| `history` | Keep snapshots | Snapshot | Earlier snapshots |
| `comparer` | Find changes, without using the network | Two snapshots | A list of changes with a level |
| `report` | Print the answer | Changes | Text or JSON |

### Decisions and why

- **Compare with the project's own past.** There is no universal "correct" setting, so the last known good state is the most useful reference.
- **Rank changes.** New name servers deserve a call today. A renewed certificate usually does not. If everything is urgent, people stop reading.
- **Ask more than one resolver.** Large sites give different answers in different places. A single answer would cause false alarms.
- **A failed lookup is not a change.** It is reported as "could not check".

## Try the idea by hand

These commands show the records for any address. All of them are public:

```bash
dig +short NS stellar.org
dig +short A stellar.org
curl -s https://stellar.org/.well-known/stellar.toml | sha256sum
```

Run them today and again next week. `domainwarden` will do this for many projects, remember the answers and explain the difference.

## First version

It is finished when all of these are true:

- [ ] One command saves a snapshot of one address.
- [ ] A second command lists what changed between two snapshots.
- [ ] Tests cover a real change, no change, records in a different order, and a failed lookup.
- [ ] It runs on saved data without a network.
- [ ] Ten projects can be listed in a settings file.

Planned layout:

```text
cmd/domainwarden/     command line
internal/recorder/    read public records
internal/history/     save and load snapshots
internal/comparer/    find and rank changes
internal/report/      text and JSON
testdata/             saved snapshots
```

Planned language: Go, whose standard library already covers name lookups, certificates and web requests.

## Roadmap

| Stage | Work |
|---|---|
| 1. One address | Name servers and address records, before and after |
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
