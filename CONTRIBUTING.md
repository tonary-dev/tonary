# Ways of working

This is the workflow for everyone who changes the repository, people and coding agents alike. [AGENTS.md](AGENTS.md) adds the design rules agents apply while writing code, and [docs/README.md](docs/README.md) says where documentation goes.

## Roles

The **operator** is the project owner. The operator sets direction, takes what is escalated, chooses between prototypes, and performs acceptance on real hardware and the real library.

## Layout

The tree grows as code needs it; do not create a directory before something lives in it.

| Path | Holds |
| --- | --- |
| `docs/` | Documentation, organised as [docs/README.md](docs/README.md) describes |
| `proto/`, `buf.yaml`, `buf.gen.yaml` | Protobuf API schemas and their generation (DEC-14) |
| `internal/gen/`, `web/src/gen/` | Generated Go and TypeScript code, committed and never edited by hand |
| `cmd/<binary>/` | Go entry points; composition only |
| `internal/<domain>/` | Server domain code, one package tree per owning boundary in [architecture.md](docs/design/architecture.md) |
| `web/` | React web client (DEC-09) |
| `flake.nix`, `scripts/` | Development shell, the repository's commands and their shared cache setup |

Player and engine locations follow from M5. Fixtures live beside the tests that use them, in `testdata/`. The generated music library shared by several packages lives in [`internal/musicfixture`](internal/musicfixture/). Use `tonary` where code needs the product's name, and keep it out of persisted identifiers and stored data (Q-01).

## Tools and verification

Every tool comes from the flake's development shell; add a tool there, never to a machine. One command verifies the repository, after another has fetched its dependencies, and CI runs the same two:

```sh
nix develop -c scripts/prepare  # with network: Go modules and npm packages, as locked
nix develop -c scripts/check    # without network
```

After editing dependencies, `nix develop -c scripts/refresh` (with network) brings `go.mod`, `go.sum` and `web/package-lock.json` in line. After editing a schema, `nix develop -c buf generate` updates the generated code; `scripts/check` fails while it is stale. `TONARY_CACHE`, when set to an absolute writable directory, holds the caches of all three scripts.

`scripts/check` runs without network access, so everything it needs comes from the development shell, from files in the repository or from what `scripts/prepare` fetched. Together with review it is the gate on a merge, so it must cover everything that matters. When a change introduces a new kind of source, test or architectural rule, extend `check` in the same change. Never weaken a check to get a change through. Tests that need hardware or a real library are not part of `scripts/check`; they are the operator's acceptance step, described in the task.

## Issues

All work starts from a GitHub issue. An issue carries exactly one kind label:

| Label | Use | Result |
| --- | --- | --- |
| `kind/task` | A change one attempt can finish and verify | A merged pull request |
| `kind/design` | A decision or design to settle before work is filed | A change to `docs/design/` or the decision register, and the issues that follow from it |
| `kind/spike` | One question that needs an experiment | A report in `docs/spikes/` that recommends a decision |
| `kind/epic` | A parent that groups other issues | Nothing of its own |

The body says what is wrong or missing, names the roadmap deliverable and the `REQ`, `DEC` or `Q` entries that apply, and ends with a line that begins exactly `**Done when:**` followed by criteria a test or a reader can observe. An issue that depends on another uses GitHub's blocked-by link, not prose. The `Priority` field orders the work.

Mention problems you notice elsewhere as follow-up issues, without acting on them.

## How changes are made

[Kindling](https://github.com/katl-dev/orchestrator) develops the repository from its issues; until its instance for this repository is running, changes are made by hand as described at the end of this section. Kindling plans an issue, runs an agent on it in a sandbox built from the commit's development shell, runs `scripts/check`, opens the pull request, has the change reviewed by a different model family, and merges it once the review approves and CI is green. Agents hold no authority: they change files in their worktree and return a result, and kindling carries out every side effect. An attempt that cannot finish says what it needs, and kindling escalates to the operator what a rule cannot settle.

A change to [docs/north-star.md](docs/north-star.md) is a risky change and gets the stronger reviewer.

A person working by hand uses [jj](https://jj-vcs.github.io/jj/) colocated with Git: one change per issue, rebased onto `main@origin`, pushed as a bookmark and opened as a pull request that follows the template. `main` accepts only pull requests whose check has passed, and is never rewritten.

The repository is public. Never commit secrets, private library contents, listening data or copyrighted audio; fixtures use synthetic, public-domain or authorised material.

## The north star and decisions

[docs/north-star.md](docs/north-star.md) holds the requirements and principles and binds every change. It changes only in an issue and pull request of its own; a task that conflicts with it stops and reports the conflict.

The [decision register](docs/decisions/README.md) records every decision and open question, and its header defines what each status allows. A decision is recorded through a `kind/design` issue, or a `kind/spike` issue when the question needs evidence first:

1. The change adds or updates the `DEC` entry in the register. If the decision is expensive to reverse, it also adds a record in `docs/decisions/` from [the template](docs/decisions/0000-template.md), linked from the entry.
2. The change contains only the decision, separate from the code that builds on it, so that the decision is visible on its own.

Where a roadmap item says the operator chooses, the issue presents the evidence and waits for that choice.

## What needs the operator first

Stop and say so before doing any of these, and do the rest without asking:

- Adding a dependency whose licence is not clearly compatible with Apache-2.0 (DEC-11), or one that makes an external service mandatory.
- Touching real endpoints, the real music library or any deployed installation.
- Publishing anything beyond a merged pull request: releases, images, packages, or changes to repository settings, CI secrets and workflow permissions.
