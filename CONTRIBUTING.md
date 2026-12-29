# Ways of working

This is the workflow for everyone who changes the repository, people and coding agents alike. [AGENTS.md](AGENTS.md) adds the design rules agents apply while writing code, and [docs/README.md](docs/README.md) says where documentation goes.

## Roles

The **operator** is the project owner. The operator sets direction, takes what is escalated, chooses between prototypes, and performs acceptance on real hardware and the real library.

## Layout

The [application structure](docs/design/architecture.md#application-structure) gives examples for a protected read, an import and a web view. Adapt the layout to the feature. Create a directory with its first working code.

| Path | Holds |
| --- | --- |
| `docs/` | Documentation, organised as [docs/README.md](docs/README.md) describes |
| `proto/`, `buf.yaml`, `buf.gen.yaml` | Protobuf API schemas and their generation (DEC-14) |
| `internal/gen/`, `web/src/gen/` | Generated Go and TypeScript code, committed and never edited by hand |
| `cmd/<binary>/` | Go process entry points and lifecycle |
| `internal/server/` | Server assembly shared by the executable and application tests |
| `internal/<domain>/` | Server domain code, one package tree per owning boundary in [architecture.md](docs/design/architecture.md) |
| `experiments/` | Disposable experiments and their shared trial inputs, outside the production dependency graph |
| `web/` | React web client (DEC-09) |
| [`kindling/roles/`](kindling/README.md) | Tonary’s instruction supplements and how to install a reviewed revision |
| `flake.nix`, `scripts/` | Development shell, the repository's commands and their shared cache setup |

Player and engine locations follow from M5. Fixtures live beside the tests that use them, in `testdata/`. The generated music library shared by several packages lives in [`internal/musicfixture`](internal/musicfixture/). Tests that need PostgreSQL use [`internal/pgtest`](internal/pgtest/). Use `tonary` where code needs the product's name, and keep it out of persisted identifiers and stored data (Q-01).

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
| `kind/epic` | A feature or outcome with tasks or smaller feature epics underneath it | Observable behaviour demonstrated by the feature, with a named test or operator observation |

Put work under the most specific applicable epic. Every issue says who needs what, the milestone and applicable requirements and decisions. Finish with one line beginning **Done when:** and observable criteria. Use actual GitHub blocked-by relationships for prerequisites. The Priority field orders ready work.

### Deliver a feature

Name an ordinary use and the failure that would fool a plausible implementation. State the starting condition, user action and result in the feature epic. Identify the child that will demonstrate it through the real application. A parent that integrates several features needs a scenario crossing those boundaries. It should add one observation that none of its children can establish alone.

Plan the smallest useful slice first. The task connecting the final necessary parts ships the executable scenario alongside the behaviour. Where an existing task already connects them, amend that task. When wiring is substantial, give it an ordinary implementation task with explicit dependencies on only the leaves it uses. Never make a child wait for its own parent. Work that can use a settled contract may proceed in parallel. A mock of another child does not establish integration.

Kindling closes an epic from the closure of its children, including work closed as not planned. It does not execute the epic's criteria. Keep a link from the epic to the task and test that establish the outcome. If that task is split, moved or cancelled, transfer the obligation to a child and verify the link first. Review the actual test and recorded result before counting the outcome towards a milestone. An epic that closes without evidence leaves an unmet milestone criterion.

Operator-only evidence belongs to a separately identified operator-owned child kept open until observed. Keep real hardware and personal data out of automation. Record only a sanitised outcome. Do not use automatic closure as proof of a listening trial.

### Keep the feedback loop short

Use the narrowest boundary that can disprove the likely mistake. Keep most permutations with the owner. Cross real boundaries once per distinct feature risk, using a tiny deterministic collection and a temporary database. Exercise production route registration, authorisation, persistence and composition. Substitute an issuer, storage fault or rendering device at the external boundary. Assert the resulting state through a second client, reopened store or captured output. Use a real browser for a workflow whose risks include generated bindings, navigation or interaction.

Run automated checks through `nix develop -c scripts/check`. Keep the default suite offline. Reuse immutable, generated inputs across cases and isolate mutable state. Synchronise on observable state with a deadline. Avoid arbitrary sleeps and external services. Measure the warm full check before and after adding an expensive category. Investigate the slowest repeated setup before multiplying processes. A timing target needs representative runner measurements.

For an experimental result, record the exact question, alternatives, disqualifying evidence and decision it informs. Link follow-up work and keep implementation behind the decision it needs. Do not treat a successful prototype as a production dependency.

Mention problems you notice elsewhere as follow-up issues, without acting on them.

## How changes are made

[Kindling](https://github.com/katl-dev/orchestrator) takes work from the issue tracker. Each task must be implementable from the issue, governing decisions and owning design. Include affected callers, scope exclusions and the observation that distinguishes correct behaviour. Kindling owns scheduling and publication for managed work. Its agents return results from isolated worktrees. Escalate unresolved product decisions to the operator.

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
