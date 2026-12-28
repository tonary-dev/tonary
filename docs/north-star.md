# Tonary: north star

**Status:** binding. This document says what Tonary is for, what it must do and which properties every part of it must keep. It does not describe mechanisms: each area has its design under [design/](design/), choices are recorded in the [decision register](decisions/README.md) and the order of work is in the [roadmap](product/roadmap.md). Those may change without this document changing.

## Why

People who collect music have already made a deliberate investment in finding, buying, ripping and curating it. Tonary makes that collection easier to understand, more rewarding to explore and more flexible to play: a rich library, personalised discovery and a controllable audio system, self-hosted and centred on the music the listener owns. [vision.md](product/vision.md) describes the audience, the experiences and the scope.

## Changing this document

Everything here binds every change, in the way [Weighing what is here](#weighing-what-is-here) sets out. A design or implementation that needs to break a requirement or principle changes this document first, in an issue and pull request of its own that states what is wrong with the current text and what the change costs. Such a change is reviewed as a risky change. An agent that finds its task in conflict with this document reports the conflict as the result of the task rather than working around either.

IDs are never reused or renumbered.

## Weighing what is here

Most of this document states goals, and a goal is weighed. Each principle names something to protect, and a design protects it as far as the harm prevented justifies what that costs the people who listen to and run Tonary (PP-10). Words such as "preserve", "keep" and "must" in a principle say what matters; they do not say that any cost is acceptable to secure it.

Four limits are not weighed, because breaking one cannot be undone or breaks the trust the product rests on.

- Nothing modifies, renames, moves or deletes anything in a source media root (PP-2).
- Every read, media access and command is authenticated and authorised on the server (PP-8, PP-9).
- A strict bit-exact request is not served with an altered signal unless the listener is told (PP-6).
- Secrets are not logged or exposed (EP-7).

Where a goal conflicts with its cost, prefer an outcome that can be corrected afterwards over a safeguard that is paid for every time. A wrong automatic match that is visible and can be undone usually costs less than a step, a wait or a question on every occasion.

Where the trade-off is one a listener or operator would notice, the design states it as a choice with its alternatives and does not settle it silently at the most cautious end.

## Requirements

Each `REQ` is something the product must do. Requirements say what, not how or when.

| ID | Requirement |
| --- | --- |
| REQ-01 | Self-hosted Linux server with an API and web frontend; future native iOS and Android clients. |
| REQ-02 | Read-only source music, including mounted network storage; authoritative editable library and tags in application-owned persistent state. |
| REQ-03 | Multi-format ingestion, organisation, tagging, multiple metadata sources, reconciliation, playlists and smart playlists. |
| REQ-04 | User-customisable browse groups for artist navigation that are not dictated solely by literal credits. |
| REQ-05 | Music discovery, personalised recommendations and radio with configurable AI/embedding capabilities, centred on the local collection. |
| REQ-06 | Zones, playback, transcoding, DSP, EQ, filter configuration, VST plugin support and bit-exact playback capability. |
| REQ-07 | Routed endpoint addressing as a first-class path; L2 discovery must not be mandatory for native endpoints. |
| REQ-08 | Direct or proxy-fronted OIDC, multiple users and group-based permissions. |
| REQ-09 | Kubernetes deployment and a practical path to existing Pi 4B and Node 2i equipment, with replacement of the endpoint OS or Node hardware acceptable. |
| REQ-10 | Configuration and diagnostics suitable for technically capable operators. |
| REQ-11 | The playback engine is swappable: the server drives it only through a defined API, and the same engine runs either inside the server process or as a separate sidecar process. |

## Product principles

### PP-1 — Local library first

The user's collection is the primary source of playable music and the centre of the experience. Search, browsing, queues and local playback remain usable when external services or AI providers are unavailable. External catalogue entries are represented separately from owned, available media.

### PP-2 — Source media is immutable

Never modify, rename, move or delete source audio, embedded tags or adjacent artwork in a configured media root. Enforce read-only mounts and permissions where supported. User corrections and organisational decisions are durable database state. Derived files and caches belong to application-managed storage. Metadata export, if implemented, targets an explicitly chosen destination outside the source roots.

### PP-3 — Identity, evidence and presentation are independent

Physical paths, artist credit strings, third-party identifiers and browse group names have different meanings. Model them separately where the distinction affects behaviour. A user's grouping preference must not erase factual credits or merge distinct artistic identities. Preserve enough evidence to explain and revise uncertain matches.

### PP-4 — Automation must be accountable

Metadata providers and AI supply evidence or proposals. Changes to canonical or user-curated state pass through the owning domain's validation and policy. Preserve provenance and make automated corrections inspectable and reversible. Manual locks and explicit edits take precedence under a documented policy.

### PP-5 — Listening is the primary interaction

Browsing and discovery should lead naturally to playback. Album ordering, continuous mixes, gapless transitions and intentional listening sessions matter. Administrative complexity belongs in appropriate management views and should not dominate the listener's home page.

### PP-6 — Fidelity is a contract

Audio transformations must be deliberate and observable. A strict bit-exact policy cannot silently fall back to an altered signal. Declare the boundary at which fidelity is measured and the limits of the available evidence. Negotiated capabilities and observed behaviour take precedence over marketing terms.

### PP-7 — Connectivity is independent of discovery

Endpoints have stable identities and configurable addresses. Explicit registration and routed unicast are supported without a shared L2 domain. Do not require multicast forwarding or broadcast reflection for the native player. Document any third-party transport that imposes a narrower network topology.

### PP-8 — User control and privacy

Users control storage, metadata policies, recommendation settings and AI providers. Make remote data transfers explicit and opt-in. Keep personal listening data scoped to its owner unless shared deliberately. Distinguish ordinary user, administrative and device authority.

### PP-9 — The API is the product contract

First-party clients use the application API for product operations. Enforce permissions and domain invariants on the server. UI state and transport-specific details do not define library or playback semantics. Maintain a deliberate API compatibility strategy as external clients appear.

### PP-10 — The user's time and attention count

Effort asked of the listener or operator, time before the product is useful and anything that demands attention are costs. A design that adds a duty, a wait or a decision justifies it by the harm it prevents and by why the system cannot carry it instead.

Ordinary habits should create no work: retagging files, reorganising folders, remounting storage and replacing a file with a better copy are what people with a collection do. Prefer acting on the likely reading and making the result easy to see and undo; ask first only where a wrong guess is costly and cannot be undone. The [experience steers](product/experience.md) say what this looks like in use.

## Engineering principles

### EP-1 — Local ownership and high cohesion

Put behaviour, validation and state changes together under the domain that owns them. A feature should be understandable and changeable primarily within that boundary. Cross-domain interaction uses deliberate contracts with domain language and explicit inputs.

### EP-2 — Minimise dependency reach

Prefer a small amount of duplicated implementation over a shared abstraction that makes unrelated features depend on each other. Extract a shared component when it represents the same invariant or capability with an identified owner and a stable contract. Do not centralise code solely because it looks similar.

Keep dependency direction visible and acyclic. Avoid broad utility packages, service locators, global registries and interfaces with unrelated capabilities. Infrastructure dependencies belong at the boundaries of the domains that use them.

### EP-3 — Start with concrete behaviour

Use a modular server deployment initially. Add process or service boundaries when isolation, scheduling, hardware access or operational requirements justify them. Establish those boundaries in code first where appropriate. Avoid distributed coordination, brokers, caches and extension frameworks without a concrete use case.

### EP-4 — Explicit lifecycle and failure

Model ingestion, reconciliation, playback and background work with explicit transitions and cancellation. Retries must be bounded and safe. Distinguish unavailable dependencies, invalid data, unsupported operations and internal failures. Handle replays, partial completion and restart recovery at the appropriate owning boundary.

### EP-5 — Rebuildable derivations, durable decisions

Search indexes, embeddings, recommendations and analysis caches are derived data. Preserve the source observations, stable identities, user edits, preferences and history needed to rebuild them. Version derived algorithms and invalidate stale data intentionally.

### EP-6 — Observable, testable correctness

Expose enough evidence to identify a failing component and its likely cause. Verify behaviour with realistic fixtures and fault injection, especially read-only storage, metadata ambiguity, network interruptions and audio sample integrity. Performance claims need reproducible measurements.

### EP-7 — Secure and operable by default

Keep authentication, authorisation, secrets and network trust boundaries explicit. Use least privilege for filesystem mounts, database access and player credentials. Document backup and restore, migrations, configuration and failure behaviour. Optional integrations must have bounded resource use and must not compromise core playback.
