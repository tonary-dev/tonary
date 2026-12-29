# Documentation

**Status:** repository documentation guide. Owns the index and rules for writing and interpreting documents.

Each fact has one owning document, chosen by what kind of fact it is. The directory tells you how much weight a file carries.

## Index

### North star

- [north-star.md](north-star.md): what Tonary is for, its requirements (`REQ`) and its product and engineering principles (`PP`, `EP`). Binding, and changed only through its own process.

### `product/` — direction and plan

- [vision.md](product/vision.md): product vision, audience, experience and scope. Direction.
- [experience.md](product/experience.md): steers for how Tonary should feel to listen to and to run. Direction, weighed under PP-10.
- [roadmap.md](product/roadmap.md): deliverables (`M`), their order and the current focus. Plan.

### `design/` — how Tonary is meant to work

Kept true to the code. One file per owning area.

- [architecture.md](design/architecture.md): ownership boundaries, runtime, API, persistence, security and deployment.
- [domain.md](design/domain.md): the glossary and the semantics of library, people and playback entities.
- [library.md](design/library.md): media roots, scans and their evidence, and the continuity of assets and tracks.
- [metadata.md](design/metadata.md): how tags become the releases, tracks, artists and artwork that people browse.
- [api.md](design/api.md): conventions every API operation follows, principals and media access included.
- [identity.md](design/identity.md): users, sign-in, sign-in sessions, roles and what each role may do.
- [web.md](design/web.md): the structure of the web client and what every view has in common.
- [sessions.md](design/sessions.md): zones, sessions, queues and how a browser plays.
- [history.md](design/history.md): what is remembered of what a person played, and who may read it.
- [playback.md](design/playback.md): the engine boundary, fidelity, formats, DSP and transport.
- [discovery.md](design/discovery.md): listening, discovery, recommendations and AI.

### `decisions/` — why it is that way

- [README.md](decisions/README.md): the register of decisions (`DEC`) and open questions (`Q`) with their status.
- [0000-template.md](decisions/0000-template.md): the template for a decision record.
- [0020-media-identity.md](decisions/0020-media-identity.md): rationale for durable media and track identities.
- [0036-recording-identity.md](decisions/0036-recording-identity.md): why recordings span releases and playlists retain the chosen tracks.
- [0037-metadata-fields.md](decisions/0037-metadata-fields.md): why Tonary retains observations separately from field definitions and personal tags.
- [0038-database-upgrades.md](decisions/0038-database-upgrades.md): why the server upgrades one ordered history and how a failed upgrade can resume.

### `spikes/` — evidence

- [README.md](spikes/README.md): reports of spike issues, one file per issue, listed by the directory rather than here.

### Elsewhere

- [CONTRIBUTING.md](../CONTRIBUTING.md): the workflow for people and agents.
- [AGENTS.md](../AGENTS.md): design rules agents apply while writing code.
- [Kindling roles](../kindling/README.md) documents Tonary’s role supplements and how the operator selects a revision.

## How to read them

Two things bind every change: the north star, and decisions marked accepted. A proposed decision is the working basis until evidence says otherwise. Everything else is direction: it describes intended behaviour for the deliverable that names it and is not an instruction to build it now.

The documents specify intent and observable behaviour. Schemas, wire formats and package layout emerge through implementation and focused decisions. When two documents conflict, resolve the discrepancy explicitly in the register rather than treating either as an implicit override.

## Where new writing goes

| What you are writing down | Where it goes |
| --- | --- |
| A rule that binds every change, or something the product must do | `north-star.md`, in a pull request of its own |
| What using or running Tonary should feel like, across areas | `product/experience.md` |
| A choice between alternatives, or a question nobody has answered | `decisions/`: a register line, and a record when it is expensive to reverse |
| How an area behaves: its terms, states and invariants | That area's file in `design/` |
| The meaning of a term | `design/domain.md`, once; other files link to it |
| The order of work and what a deliverable contains | `product/roadmap.md` only |
| The detail of one task | Its GitHub issue |
| How to deploy, configure, back up or diagnose | `operations/`, created with the first deployable release |
| How to contribute, or what agents must do | `CONTRIBUTING.md` or `AGENTS.md` |
| API reference | Comments in the `.proto` files; the reference is generated |
| Why a piece of code is the way it is | A comment or package documentation beside it |
| The question and findings of an experiment | `spikes/<issue number>-<slug>.md`, written by its spike issue |
| Callers left behind by an unfinished refactoring | `open-migrations.md`, which exists only while work remains |

Status reports, progress summaries, per-task plans, analysis of a single change and copies of what an issue or pull request already says do not get a document.

## Rules for adding or splitting a file

- Add a `design/` file when a deliverable starts work in an area that no existing file owns. Do not create one ahead of the work.
- Split a file when it serves two owning areas or two audiences, not at a line count.
- Open every document with a status line saying how binding it is and what it owns.
- List every document in the index above in the same change that adds it.
- Use lowercase kebab-case filenames.
- Refer to requirements, principles and decisions by ID or link; never restate them.
- A change that makes a document untrue updates it in the same change.

`scripts/check` enforces what it can: links resolve, every file under `docs/` is in the index (spike reports aside), every ID referenced is defined exactly once, and every decision record is linked from the register.
