# What Tonary must deliver

**Status** — Binding. This document governs changes under [Weighing what is here](#weighing-what-is-here). The [vision](product/vision.md) describes the experience. The [decision register](decisions/README.md) records how we intend to deliver it and the [roadmap](product/roadmap.md) sets the order.

## Why

Tonary helps people get more out of the music they own. A listener who knows what they want can reach the right edition and play it where they are. Someone with nothing in mind can find an album worth hearing. Both can trust what Tonary says about their collection and the sound it delivers.

## Changing this document

Everything here binds every change, in the way [Weighing what is here](#weighing-what-is-here) sets out. A design or implementation that needs to break a requirement or principle changes this document first, in an issue and pull request of its own that states what is wrong with the current text and what the change costs. Such a change is reviewed as a risky change. An agent that finds its task in conflict with this document reports the conflict as the result of the task rather than working around either.

IDs are never reused or renumbered.

## Weighing what is here

Most of this document states goals, and a goal is weighed. Each principle names something to protect, and a design protects it as far as the harm prevented justifies what that costs the people who listen to and run Tonary (PP-10). Words such as "preserve", "keep" and "must" in a principle say what matters; they do not say that any cost is acceptable to secure it.

Four limits are not weighed, because breaking one cannot be undone or breaks the trust the product rests on.

- Nothing modifies, renames, moves or deletes anything in a source media root (PP-2).
- Every read, media access and command is authenticated and authorised on the server (PP-8, PP-9).
- When strict bit-exact playback is requested, Tonary refuses a path that cannot preserve the signal at the declared boundary (PP-6). Changing the policy requires an explicit choice.
- Secrets are not logged or exposed (EP-7).

Where a goal conflicts with its cost, prefer an outcome that can be corrected afterwards over a safeguard that is paid for every time. A wrong automatic match that is visible and can be undone usually costs less than a step, a wait or a question on every occasion.

Where the trade-off is one a listener or operator would notice, the design states it as a choice with its alternatives and does not settle it silently at the most cautious end.

## Requirements

These are capabilities of the product over its lifetime. The roadmap chooses which capability to deliver next. A later capability warrants an early experiment when its outcome could change a decision we need to make now.

| ID | Requirement |
| --- | --- |
| REQ-01 | Run a self-hosted music system on Linux. Give listeners a responsive web client, native iOS and Android experiences and an API through which clients can perform product operations. |
| REQ-02 | Use local and network-mounted collections in place, including several roots. Keep edits, tags and organisation in recoverable application-owned storage. |
| REQ-03 | Understand multiple audio formats, preserve credits and editions, reconcile metadata from multiple sources and let people correct, organise and search the collection, including through playlists and smart playlists. Compare track lists, pressings and transfers within an album and remember a preferred version independently of file layout. |
| REQ-04 | Let listeners browse artists, aliases, collaborations and related projects in overlapping groups of their choosing while retaining the original credits. |
| REQ-05 | Help people choose music from their collection through rediscovery, personalised recommendations and radio. Let them control whether and how optional AI contributes. |
| REQ-06 | Play albums and queues in chosen zones. Support gapless listening where formats permit, transcoding, strict bit-exact playback and configurable, ordered audio processing chains. Let listeners save, select and bypass output-specific correction presets including headphone equalisation. Report what ran and what can be verified. |
| REQ-07 | Enrol, reach and diagnose native endpoints across routed IPv4 and IPv6 networks using explicit addressing, independently of local discovery. |
| REQ-08 | Let households share a library and equipment with separate identities, group-based access and private listening data. Support existing sign-in infrastructure directly and through a trusted proxy. |
| REQ-09 | Support deployment in Kubernetes and playback on a modest Linux endpoint connected to an external audio system. Give existing network-player owners a practical route to listening, including replacement hardware where necessary. |
| REQ-10 | Let an operator configure, diagnose, upgrade, back up and restore Tonary. Show which component failed and how to recover without exposing private data. |
| REQ-11 | Allow a different playback implementation or device family to serve a zone without changing library identities, rebuilding queues or losing listening history. Keep playback intent and policy independent of the implementation that delivers sound. |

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

Audio transformations must be deliberate and observable. Describe the boundary at which fidelity is measured and the limits of the evidence. A strict request fails with an explanation if preservation cannot be established there. A listener can explicitly choose a processed path. Report its actual effects, including gain, conversion and any unknown downstream behaviour.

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

Start with the smallest design that delivers the behaviour. Add a process boundary when isolation, scheduling, hardware access or operational requirements justify it. Prove the responsibilities in code first where practical. Additional infrastructure and extension mechanisms need a concrete use case.

### EP-4 — Explicit lifecycle and failure

Model ingestion, reconciliation, playback and background work with explicit transitions and cancellation. Retries must be bounded and safe. Distinguish unavailable dependencies, invalid data, unsupported operations and internal failures. Handle replays, partial completion and restart recovery at the appropriate owning boundary.

### EP-5 — Rebuildable derivations, durable decisions

Search indexes, embeddings, recommendations and analysis caches are derived data. Preserve the source observations, stable identities, user edits, preferences and history needed to rebuild them. Version derived algorithms and invalidate stale data intentionally.

### EP-6 — Observable, testable correctness

Expose enough evidence to identify a failing component and its likely cause. Verify behaviour with realistic fixtures and fault injection, especially read-only storage, metadata ambiguity, network interruptions and audio sample integrity. Performance claims need reproducible measurements.

### EP-7 — Secure and operable by default

Keep authentication, authorisation, secrets and network trust boundaries explicit. Use least privilege for filesystem mounts, database access and player credentials. Document backup and restore, migrations, configuration and failure behaviour. Optional integrations must have bounded resource use and must not compromise core playback.
