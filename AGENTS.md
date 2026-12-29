# Repository guidance for coding agents

## Purpose and sources of truth

This project is a self-hosted music library, discovery and playback system. [CONTRIBUTING.md](CONTRIBUTING.md) is the workflow: read it before your first change. [docs/README.md](docs/README.md) indexes the documents, explains which bind a change and says where new writing goes.

Before changing behaviour, read the [north star](docs/north-star.md), the entries in the [decision register](docs/decisions/README.md) your task names, and the design document for the area. Read the [vision](docs/product/vision.md) before making architectural changes. Preserve requirements and accepted decisions, and build on proposed decisions as the working basis. Proposed or open choices are not instructions to implement every possible feature.

When adding an entry point, package or cross-domain operation, consult the [application structure](docs/design/architecture.md#application-structure). The examples can evolve. A different layout alone is no reason to request a redesign or block a change. Identify the owner and trace a caller to the effect. If a change adds another way to reach that effect, show which test would catch disagreement between the paths. Add packages with their first working behaviour. Do not manufacture empty modules, interfaces, services or frameworks to match diagrams or future roadmap items.

## Working rules

- Verify with `nix develop -c scripts/check`. It is the only verification command and runs without network access, on what `nix develop -c scripts/prepare` fetched with network; `nix develop -c scripts/refresh`, also with network, updates lock files after a dependency edit. Extend `check` when you add a new kind of source or test, and do not invent other verification commands.
- An orchestrator normally runs you on one issue: it gives you a worktree, and it commits, pushes, opens the pull request and merges. Follow its brief for those mechanics and return the result it asks for. Only when you work directly for the operator do the version-control steps in CONTRIBUTING.md apply to you.
- The north star binds every change. If your task conflicts with it, report the conflict as the result of the task; a change to the north star is its own issue and pull request. If a task cannot proceed without settling an open question (`Q`), or needs an alternative to a recorded decision, stop and say what decision is needed rather than choosing silently in code; the decision is its own issue.
- CONTRIBUTING.md lists what needs the operator first: dependencies not clearly compatible with Apache-2.0, real hardware or library access, and publishing.
- The current focus is stated at the top of the [roadmap](docs/product/roadmap.md). Work outside it needs a task that says so.
- For an implementation task, read the nearest feature epic and identify the scenario this change enables. If the task joins the parts needed to demonstrate the outcome, include its executable scenario under the [feature workflow](CONTRIBUTING.md#deliver-a-feature). Preserve the release evidence when tasks move.

## Before changing code

Identify the behaviour to change, the module that owns it, the state it may mutate and the invariant or failure case it must preserve. Inspect the existing code and tests for those semantics. Identify how the proposed change affects dependencies, external contracts and persistence.

Prefer the smallest coherent change that implements the requested behaviour. If the existing design prevents that change from staying local, decide whether a small boundary correction is necessary and explain why. Do not use a feature as justification for unrelated repository-wide restructuring.

## Architecture and dependency rules

These apply EP-1 to EP-3 to day-to-day code.

- Keep domain behaviour with its owning data and invariants. Do not move policy into handlers, generic stores, framework callbacks or arbitrary helpers to avoid modelling the real owner.
- A dependency must earn its place. Ask whether the caller needs the complete subsystem or just a narrow capability. Prefer explicit parameters, stable identifiers, small contracts and consumer-owned interfaces where appropriate.
- Do not import a feature module solely to obtain a trivial helper, unrelated DTO or error constant. Implement small local equivalents when they have different reasons to change.
- Similar code is not sufficient evidence of a shared abstraction. Share when behaviour represents the same semantic invariant, or a proven stable capability, with a clear owner and independent tests.
- Avoid shared mutable state, broad utility packages, global registries, service locators, god interfaces and dependency cycles. Use explicit composition at appropriate application boundaries.
- Keep provider APIs, database representations, web types, transport frames and native codec structures from becoming the internal domain model. Translate at their boundaries.
- Do not let one domain bypass another domain's validation by mutating its internal database state or structures. Use an intentional contract. Avoid network separation solely to enforce code ownership.
- Prefer concrete implementations. Add abstractions when a concrete second use case, runtime boundary or testing need warrants one. A future provider mentioned in the roadmap alone is insufficient.
- Avoid mandatory external services and large dependencies for isolated convenience. Evaluate build, runtime, licensing, security and operational cost of additions.

## Limits and goals

The north star says how its principles are weighed: four are limits, and the rest are goals a design serves as far as their cost to the listener and operator is justified (PP-10). Cite the ID when a change or review turns on one.

These limits hold whatever they cost.

| Limit | What a change does not do |
| --- | --- |
| PP-2 | Write, rename, move or delete anything in a source music root, or place derived files beside source media. |
| PP-8, PP-9 | Skip server-side authentication or authorisation on any read, media access or command. |
| PP-6 | Deliver an unverified or altered signal under a strict bit-exact request. |
| EP-7 | Log or expose secrets. |

The rest are goals. Each row says what a change protects. How far to go is a judgement: weigh the harm prevented against the duty, wait or decision it puts on a person, prefer an outcome that can be corrected over a safeguard paid for every time, and say so in the change when the trade-off is one a listener or operator would notice. The [experience steers](docs/product/experience.md) give the questions to ask.

| Entry | What a change protects |
| --- | --- |
| PP-1 | Browsing, search, queues and local playback that work without AI or an external metadata service. |
| PP-3 | Artist identity, credited text, musical relationships and browse groups kept distinct, and identity that does not rest on a path or provider ID. |
| PP-4 | The owning domain's validation, provenance and a way to undo for provider or AI output, and manual locks. |
| PP-6 | A reported signal path that matches the executed one. |
| REQ-11 | Changing the execution implementation without changing library identities, queues or listening history. |
| PP-7 | A native player that needs no discovery, multicast or shared L2 segment, and identities that are not addresses. |
| PP-8, PP-9 | The distinction between users, administrators and enrolled devices. |
| PP-10 | The listener's and operator's time: no duty, wait or decision that the system could carry itself. |
| EP-4 | An incomplete scan or unavailable root not read as deletion, and identities, corrections, playlists and history that survive rescan and relocation. |
| EP-5 | User decisions stored durably and not only in a rebuildable index or cache. |
| EP-7 | A playback path free of optional lookups, embeddings and unbounded background work, and distrust of file contents, provider metadata, model output and plugin code. |

## Implementation practice

Use simple domain-specific code with clear naming, explicit state transitions and typed or structured errors where useful. Establish cancellation, ownership, cleanup and retry behaviour for work that crosses an asynchronous boundary. Avoid speculative concurrency. Persist authoritative state with deliberate transaction and migration semantics.

For API changes, consider validation, permissions, stable IDs, compatibility and reconnect behaviour. For playback changes, distinguish desired state from observed output and protect against stale session events. For background jobs, define idempotency and bounded resource consumption. For metadata, distinguish missing, conflicting and unavailable evidence.

## Tests and verification

Add or update tests for the behavioural change and relevant failure cases. Prefer realistic fixtures and public domain contracts over mocks of internal implementation details. Small unit tests are useful for pure rules; integration tests are essential for transactions, media storage, authentication and audio transport. Use known sample vectors for fidelity claims. Use synthetic, public-domain or authorised audio and metadata in repository fixtures; do not commit a user's private library or secrets.

Do not claim unrun tests passed or weaken existing tests to obtain a green result. Record actual verification and identify untested behaviour or environmental blockers. Hardware acceptance belongs to the operator: say what remains for it rather than claiming it. If an architectural dependency rule is established, test it mechanically where practical.

## Review checklist

Before completing a change, ask:

1. Can the behaviour be understood and changed mainly within its owning module?
2. Which new dependencies were introduced, and are they semantically necessary? Is their direction appropriate?
3. Did the change add a new abstraction or service without concrete requirements? Could a simpler local implementation satisfy the task?
4. Are durable state, failure, concurrency, privacy and authorisation semantics preserved?
5. Are observable behaviour and failure cases covered by meaningful tests?
6. Are changes to contracts, operational requirements or decisions documented in the same change?
7. What does the change ask of the listener or the operator, and is each duty, wait or decision justified (PP-10)?

When reporting completion, describe the implemented behaviour, the important decisions and trade-offs, what was tested and what remains unresolved. Separate observations from assumptions. Do not claim feature parity, hardware compatibility, fidelity or benchmark improvement without evidence.
