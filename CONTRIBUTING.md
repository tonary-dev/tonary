# Ways of working

This is the workflow for everyone who changes the repository, people and coding agents alike. [AGENTS.md](AGENTS.md) adds the design rules agents apply while writing code, and [docs/README.md](docs/README.md) says where documentation goes.

## Roles

The **operator** is the project owner. The operator sets direction, takes what is escalated, chooses between prototypes, and performs acceptance on real hardware and the real library.

## Layout

The tree grows as code needs it; do not create a directory before something lives in it.

| Path | Holds |
| --- | --- |
| `docs/` | Documentation, organised as [docs/README.md](docs/README.md) describes |
| `proto/` | Protobuf API schemas (DEC-14); generated code is not edited by hand |
| `cmd/<binary>/` | Go entry points; composition only |
| `internal/<domain>/` | Server domain code, one package tree per owning boundary in [architecture.md](docs/design/architecture.md) |
| `web/` | React web client (DEC-09) |
| `spikes/<slug>/` | Disposable experiments; see [spikes/README.md](spikes/README.md) |
| `flake.nix`, `check` | Development shell and the verification command |

Player and engine locations follow from M5. Fixtures live beside the tests that use them, in `testdata/`. Use `tonary` where code needs the product's name, and keep it out of persisted identifiers and stored data (Q-01).

## Tools and verification

Every tool comes from the flake's development shell; add a tool there, never to a machine. One command verifies the repository, and CI runs the same one:

```sh
nix develop -c ./check
```

CI is the only gate on a merge, so `./check` must cover everything that matters. When a change introduces a new kind of source, test or architectural rule, extend `check` in the same change. Never weaken a check to get a change through. Tests that need hardware or a real library are not part of `./check`; they are the operator's acceptance step, described in the task.

## Tasks

Work is tracked as GitHub issues, created from the task or spike template, and each names the roadmap deliverable it serves. A task states its goal, its acceptance check, the constraints that apply and what it leaves alone.

Take one task at a time and say on the issue that you have taken it. Mention problems you notice elsewhere in the issue or pull request without acting on them.

## Changes

The repository uses [jj](https://jj-vcs.github.io/jj/) colocated with Git.

- Make one change per task, with a message whose subject says what the change does and whose body says why. Reference the issue and any `REQ`, `DEC` or `Q` entries it touches.
- Work in parallel through separate jj workspaces, created beside the checkout from the remote head and forgotten once merged:

  ```sh
  jj workspace add ../tonary-<task> -r main@origin
  jj workspace forget tonary-<task> && rm -rf ../tonary-<task>
  ```

- Fetch and rebase onto `main@origin` before pushing. Push a bookmark named for the task and open a pull request; never push to `main` directly and never rewrite it.
- The pull request follows the template: behaviour, decisions and trade-offs, new dependencies with their licences, and what was actually verified.
- Merge your pull request once CI is green.

The repository is public. Never commit secrets, private library contents, listening data or copyrighted audio; fixtures use synthetic, public-domain or authorised material.

## The north star and decisions

[docs/north-star.md](docs/north-star.md) holds the requirements and principles and binds every change. It changes only in an issue and pull request of its own, reviewed as a risky change; a task that conflicts with it stops and reports the conflict.

The [decision register](docs/decisions/README.md) records every decision and open question, and its header defines what each status allows. To record or change a decision:

1. Gather evidence, with a spike if the question needs one.
2. Add or update the `DEC` entry in the register. If the decision is expensive to reverse, write a record in `docs/decisions/` from [the template](docs/decisions/0000-template.md) and link it from the entry.
3. Open a pull request that contains only the decision, separate from the code that builds on it, so that the decision is visible on its own.

Where a roadmap item says the operator chooses, the pull request presents the evidence and waits for that choice.

## What needs the operator first

Ask before doing any of these, and do the rest without asking:

- Adding a dependency whose licence is not clearly compatible with Apache-2.0 (DEC-11), or one that makes an external service mandatory.
- Touching real endpoints, the real music library or any deployed installation.
- Publishing anything beyond a merged pull request: releases, images, packages, or changes to repository settings, CI secrets and workflow permissions.
