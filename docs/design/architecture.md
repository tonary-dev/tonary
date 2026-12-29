# System architecture

**Status:** proposed logical boundaries and runtime strategy, and the working basis for implementation. Technology choices are provisional unless the [decision register](../decisions/README.md) marks them accepted.

## Structure

The listener uses a web controller to select music and a room. Closing that controller must leave the native player able to continue the authorised session. An operator supplies read-only roots, PostgreSQL and sign-in configuration, then enrols one player at a known address. Additional workers, providers and discovery services are unnecessary for this path.

Start with a modular server and a Linux player. The diagram shows responsibility and data flow. A process may contain several owners.

```mermaid
flowchart TB
    Client[Web and future mobile clients] --> API[Application API]
    IdP[OIDC provider or trusted proxy] --> API
    API --> Domains[Server domain modules]
    Domains --> DB[(Durable application database)]
    Domains --> Jobs[Background jobs]
    Jobs --> Inventory
    Jobs --> Providers[Optional metadata and AI providers]
    Domains --> Playback[Playback coordinator]
    Domains --> Inventory[Media inventory]
    Inventory -->|authorised source| Pipeline
    Playback -->|resolved plans| Pipeline[Playback engine]
    Media[(Read-only media roots)] --> Inventory
    Pipeline --> Native[Native Linux player]
    Pipeline --> Adapters[Other playback adapters]
    Native --> Output[Audio output]
    Adapters --> Hardware[External audio equipment]
```

A user request reaches an owning operation through the authenticated API. The operation checks authority at the effect. A player is separately enrolled. Its access to a source is limited to the authorised execution. It cannot browse the library or choose another file.

## Ownership

| Boundary | Owns | Consumes / exposes |
| --- | --- | --- |
| Media inventory | Roots, scan status, locations, assets and their observations, availability, and which asset a file is | Read-only filesystem; probe results; asset lookup |
| Library and reconciliation | Musical identities and relationships, representations, credits, album membership, track list equivalence, listening preferences, [fields and mappings](metadata.md#tags-as-evidence), claims, review and corrections | Inventory observations, stable references and album queries |
| Curation | Personal tags, browse groups, saved rules, playlists, user and shared membership | Library queries and stable musical references |
| Listening history | Reported plays, their origin, deletion and attribution | Validated reports from playback control, private reads |
| Discovery | Candidate generation, features, recommendation policy and ranking | Authorised library views, history and curation queries |
| Playback control | Endpoints, zones, sessions, queue occurrences, output policy, playback intent and accepted observations | A chosen version and playable representations from the library, engine capabilities and reports |
| Playback engine | Decode, processing, encoding, sample/timestamp flow and transport execution | Immutable playback plans and asset access through the engine API; output capabilities |
| Identity and authorisation | Principal mapping, permissions, device trust policy | OIDC or trusted proxy, local roles and device credentials |

These boundaries are starting points, not a required module count. Combine closely related responsibilities when the simpler design retains ownership. Split when behaviour and change patterns demonstrate a real boundary. API handlers translate requests and responses; they do not become a second home for domain rules.

No module should write another module's tables or mutate its owned entities through a shared repository abstraction. Cross-domain queries may use explicit read interfaces or owned read models. Database constraints, transactions and joins are legitimate tools within a modular application; do not create network calls just to simulate module boundaries. Multi-domain transactions, where essential, have a clearly identified application-level orchestrator and documented invariants.

Use direct calls for immediate operations. When two changes must be visible together, give the application operation one transaction. Inventory publishes an observation and the library associates it with a track inside that transaction. A failed association leaves neither visible. A later album grouping change cannot alter a stored queue. Inventory resolves asset aliases. The library resolves musical references and applies membership corrections.

## Application structure

Find the decision that changes and trace a caller to the operation that applies it. For example, the library ranks available transfers when the listener has no preferred source. Playback control records the chosen version once. Changing the ranking tomorrow should leave yesterday’s queue intact.

Keep a feature’s rules, persistence code and tests close together. These examples illustrate DEC-01 within the existing Go module. They are starting points, and directory names carry no architectural meaning of their own. Use a simpler arrangement when it keeps the decision with its owner. Split a package when its callers need independent changes or its dependencies spread into unrelated work. Update the examples when a better pattern emerges.

| Location | What belongs here |
| --- | --- |
| `cmd/tonary-server` | Read process arguments and environment, start the server, handle signals and report a safe exit reason. |
| `internal/server` | Construct the application from explicit dependencies, assemble its HTTP handler, order startup and shut down the work it starts. |
| `internal/serverinfo` | Serve the version supplied by the running binary. |
| `internal/identity` | Resolve a principal, manage sign-in sessions and apply revocation. Each protected operation checks what that principal can do. |
| `internal/inventory` | Open files under configured roots, control scans and publish changes to asset evidence. |
| `internal/library` | Interpret observations, manage releases and tracks, and resolve a listener’s choices. |
| `internal/playback` | Own zones and queues, authorise playback plans and accept execution reports. |
| `internal/history` | Record private plays from accepted evidence and handle their removal. |

### Add a protected read

Give the owning package an operation that checks authority and reads the data. A leaf service such as server information can keep its handler in the same package. When translation would bring Connect into otherwise independent library code, a package such as `internal/library/libraryapi` can keep it separate. The server supplies the library to the adapter, so the library works in its own types and has no dependency on server assembly.

Mount the handler through the server’s protected registration path. The server owns the exceptions that allow sign-in to begin and complete. New product routes require authentication by default. A request for an unknown API or media route must never fall through to the web application.

Exercise the HTTP handler assembled for the production binary. Check anonymous refusal and a permitted read through the generated client. Keep query permutations with the owner. The [API design](api.md) defines how principals reach operations and how failures reach clients.

### Import a file

For another audio format, extend the probe, for example in `internal/inventory/probe`. Inventory supplies an already opened file. The probe returns bounded evidence, including repeated and unknown fields. The library decides how to interpret an artist credit. A change to that interpretation must work from stored evidence with the root offline.

Finish the media read before opening a transaction. Inventory defines the [changes it publishes](library.md#ownership). The server supplies the library operation that applies them, so inventory can call it without importing the library. Each owner writes its own tables within the publication transaction. Test a failure during association, inspect what committed and retry. An unchanged playable file with stored observations must still acquire its track when the library first processes it.

### Add a web view

The web entry point mounts the application. As the shell grows, `web/src/app` could hold navigation, generated client transport and the query cache. Group views, queries, styles and interaction tests by feature, for example browsing under `web/src/library`. Keep the inspected version in the view. [Playing and saving](web.md#album-experience) each invoke their own server operation.

## From album to output

1. The library applies the listener’s [preferences](metadata.md#choosing-a-version) and returns the album, its track lists, available sources and the reason for the indicated selection. A listener can choose another. A choice records a preference only when requested.
2. On play, playback control asks the library to resolve the selected version to ordered track references and any transfer constraints. It checks the zone permission and stores the queue once per command identifier. Repeating the command after a lost reply returns the same effect.
3. For the next occurrence, playback control checks available representations of that track against the observed output and the requested policy. It authorises an immutable plan. Media inventory opens the selected source and checks for substitution at access time.
4. The engine applies the plan or explains why it cannot. It may prepare authorised work ahead. It cannot invent a successor, change edition, relax fidelity or take over another output.
5. Playback control validates the reporting device and execution, updates observed state and passes evidence to history. A stale report cannot rewind control state. A valid late observation may complete its own play without opening a new one. Persist the accepted observation and history effect together where loss between them would invent or discard a play.

A restart loads durable intent and queue position paused. Re-establish device identity, output capabilities, volume and ownership before authorising more sound. A lost control connection is distinct from loss of the renderer. Optional metadata and AI providers are outside this path.

## Application API

Provide an authenticated, documented API for library browsing, search, metadata edits, collection management, recommendations, endpoint management and playback control. Use stable identifiers, pagination, explicit error semantics and cancellation as appropriate. The API must expose actual state, not just the success of a requested command.

Web clients need current playback state, queue revisions, scan progress and administrative updates. Use streams that carry the latest state of what a client is watching ([api.md](api.md#change-over-time), DEC-27). A disconnected client must be able to recover authoritative state without an uninterrupted event stream. Do not expose internal database change events as the public API.

The API is defined in Protobuf and served with Connect RPC (DEC-14). The schemas are the contract: Go and TypeScript code is generated from them, and server streaming carries the event mechanism. No public API framework is required for a local spike that is explicitly disposable. [api.md](api.md) holds the conventions every operation follows, and [web.md](web.md) the structure of the first client.

## Persistence and jobs

PostgreSQL is the primary persistence mechanism (DEC-02), chosen for transactional state, relational queries, indexing and Kubernetes operation. Its full-text capabilities and optional pgvector extension may cover early search and embeddings. Validate search quality, query plans and operational cost before adding other stores.

User data, identity links, corrections, browse groups, settings and history are durable. PostgreSQL is the only authoritative store (DEC-21): a backup of the database is a backup of everything a person decided and everything needed to recognise the collection again. The server also has a data directory, which holds only derivations that can be rebuilt from the database and the media roots, artwork renditions first. Losing it costs the time to derive them again and nothing else, so it needs no backup and may be ephemeral. Search and embedding indexes should be rebuildable in the same way.

Each table has one owning package, which is the only code that writes it. The oldest PostgreSQL the server supports is the major version in the development shell, since that is the one every test runs against.

Ingestion, reconciliation, provider fetches and audio analysis are cancellable, resumable jobs with bounded resource usage. Jobs should tolerate duplicate execution, preserve progress where useful and report per-item failures. A database-backed work queue is a candidate when durable jobs become necessary. Do not add a general workflow engine or message broker before a concrete need.

Keep work that depends on mounted media scheduled where that media is accessible. Limit scanning and analysis so they cannot starve active playback. If the deployment later has multiple workers or replicas, define job ownership and leases and prevent conflicting execution. Initial single-active-server operation is acceptable; Kubernetes packaging is not a promise of active-active availability.

### Database upgrades and recovery

Under [DEC-38](../decisions/0038-database-upgrades.md), the costs to people are as follows (PP-10).

- Listeners wait while the single server is replaced and required database changes commit. Serving sooner could expose partially converted permissions or references. Scans, artwork and other rebuildable work stay off this path. Only a restore requires fresh sign-in because a snapshot can predate a revocation.
- Even a brief loss of the lock connection interrupts browsing and streams. Listeners wait for restart and resume the paused queue themselves. Reacquiring the lock and checking the schema alone cannot tell whether another server took control of a player or changed the queue during the gap. Restart discards stale work and rechecks device ownership before sound resumes. We accept interruption even on a false alarm to avoid competing playback or an unexpected restart of sound.
- The operator replaces the server with the previous process stopped. The deployment orders this automatically where possible. Two versions cannot safely scan or serve the same changing database. There is no separate migration command or approval on ordinary startup.
- The operator retains a consistent PostgreSQL backup if they want to return to the previous format. Existing deployment backups can supply it. A recovery point just before upgrade minimises lost edits. The server cannot recover overwritten values from media or choose how much recent work to sacrifice.
- On failure the operator fixes the reported cause and restarts, or selects a compatible image. Only if returning to an earlier state is worth losing subsequent changes do they restore a backup in isolation and switch over. Automatic rollback could silently discard those changes.
- On restore alone, the operator runs the target server once with `--prepare-restore` before normal startup. A snapshot can look identical to a routine restart. Always clearing sessions would sign everyone out on every restart, while omitting this step could revive revoked access.

#### One order across owners

Each owner supplies forward SQL for its own tables and the populated cases that must survive it. Server assembly owns a single ordered manifest and the database history. Identify each script by a global positive revision, stable owner and descriptive slug, for example `0005_inventory_asset_index.sql`. Store the revision, owner, slug and SHA-256 of the exact embedded bytes in each history row (the receipt for a committed step). Keep product names out of those identifiers (Q-01). Order by numeric revision starting at one. A prerequisite must appear earlier. Never derive order from timestamps, registration or directory traversal.

Append to the merged history. If inventory and identity both choose the next revision, the later contributor rebases and renumbers only the unmerged addition, even if the filenames differ. Keep merged entries and SQL immutable. Correct committed effects with a new step.

If a released script cannot commit on valid data, its owner appends a numbered variant to that revision in the manifest. Only an explicit variant may share a revision, owner and slug. Each has its own file and pinned SHA-256 digest. Number variants consecutively from zero for the original. Run only the highest variant for a pending revision and record its actual digest. Accept an existing receipt matching any listed digest for that revision without rerunning it. An older binary that lacks the variant refuses its receipt.

Require the same postconditions for every variant so later steps can run unchanged. Exercise both a database stopped before the failing revision with the triggering rows and one that already committed the original. Check that both reach the same schema and retain their respective data. A variant cannot repair already committed effects.

For pull requests, CI supplies the manifest from the target branch at the pull request's base commit as a separate input before offline verification. An initial tree predating migrations has an empty history. Failure to obtain the base tree fails the check. `scripts/check` requires every base revision and variant to retain its position within its sequence, identity, filename and digest. Only appended revisions and variants are allowed. Editing both an old file and its pin must fail this comparison.

In every checkout, the offline check verifies the pins against the SQL and compares all migration sources with the production manifest and embedded bytes one for one. Reject omissions, unexpected files, malformed entries, duplicate revisions outside the variant rule, duplicate variant numbers or filenames, gaps and reordering before constructing any keyed lookup that could hide a duplicate. Exercise the combined order on empty PostgreSQL and upgrade a populated prior prefix through the same startup operation. This catches SQL collisions such as two owners creating the same relation that filename validation cannot detect. Check retained values and constraints, since silently ignoring an existing object can hide a conflict. Startup repeats structural validation on the embedded set before writing anything.

#### Startup and interruption

1. Server assembly validates required settings and connects to a supported PostgreSQL with privileges scoped to application objects. Before inspecting history, try to take one exclusive session advisory lock with a fixed key shared across releases in that database. Use that dedicated session for all migration transactions. Refuse a competing start. Hold the lock until requests and workers have stopped. On loss of that session withdraw readiness, stop work and exit. A disconnected process may detect loss late, so the deployment still stops the previous process before replacement (DEC-10).
2. Only an empty application namespace can start without history. Bootstrap the history with the first step in its transaction. Read every row in revision order. Require an exact prefix with one accepted digest per revision. Refuse a history with extra, changed, duplicate, missing interior or unrecognised entries without changing it, even for read-only access. Never infer a version from a maximum number, adopt existing tables or repair history on startup.
3. Apply each missing revision in its own transaction, including its data conversion, invariant checks and history insert. Only the runner controls commit. Admit transactional SQL only, with no external effects or reliance on rollback of sequence allocation. Bound lock waits and execution, honour cancellation and stop at the first failure. Roll back the active step where possible and close the session. Earlier commits stand. After a lost commit reply, reconnect on the next start and read history before deciding whether to retry.
4. Require the complete matching history before opening a listener, declaring readiness or starting any domain work. A matching restart performs no migration writes. Application tests and the executable use the same gate. Exercise a failed step through production startup and check both that no route accepts requests and that no scan begins.

Report the startup phase, trusted revision if known, failure class and remedy. Omit raw database errors, SQL, row values and connection details (EP-7). Distinguish an unavailable database or busy lock from a failed step and an incompatible history. Retry after correcting a transient cause. For a reproducible conversion failure, leave the committed prefix intact and restart with a release carrying the corrected variant. For newer data run the matching server or one that contains the entire installed prefix. For divergence recover the matching build or a known good backup. Never skip a failed step, rewrite receipts or migrate down.

#### Restore boundary

Support a complete, consistent database copy including history restored into a fresh database on the same or a newer PostgreSQL major supported by the target server (DEC-21), using a transfer method compatible with both versions. The deployment supplies the copy and confirms successful completion before exposing the target. A matching history alone cannot establish that all data was restored. Keep the old database separate. Use the original application revision or any build containing that exact prefix, including across skipped releases. Returning to an older reader requires a backup it can read.

Restore with an empty data directory and the installation's configuration and read-only roots. With the deployment stopped, point the **target** binary at the isolated copy and run `tonary-server --prepare-restore`. Server assembly takes the same lock and runs the same compatibility checks and migrations as normal startup, without listening or starting workers. At the target schema it calls identity to clear all sign-in sessions and pending sign-in state in one transaction, preserving user links and ownership. A target without sign-in tables by design has nothing to invalidate.

The command exits successfully only after commit. On failure or interruption keep the copy isolated and repeat the command after correction, even if migrations already committed. Clearing sessions again is harmless. Only after success start the same binary normally against that database. Starting directly on a raw copy is unsupported. Subsequent [sign-in](identity.md#signing-in) evaluates current groups. Verify through authenticated reads that original identifiers resolve, private preferences stay separate and a revoked cookie grants nothing. Rebuild derivations on demand without requiring a rescan to recover decisions.

## Playback runtime

Keep the data path independent of metadata provider calls, AI requests and user-interface updates. Playback plans are resolved before execution and refer to authorised media, policy and endpoint capabilities. Stream data with bounded buffers, backpressure and cancellation. DSP or codec failures are propagated to the playback coordinator with meaningful diagnostics.

Use the execution boundary in [playback.md](playback.md) under DEC-31. Test replacement by running the same minimal plans against both prototypes. Keep one production engine and one binding until evidence justifies more. A native player owns the device. Neither it nor an engine owns application tables.

Native code and third-party DSP plugins may need a separate process for crash and resource isolation. Introduce that boundary when implementing plugin hosting or when the runtime demonstrably requires it. Endpoint execution owns hardware access and reports what the hardware path can actually confirm.

## Identity and trust

Support direct OIDC and a trusted authentication proxy as alternatives; direct OIDC with administrator and listener roles comes first (DEC-16), and [identity.md](identity.md) specifies it. In direct mode validate issuer, audience, signature, expiry and relevant flow protections. Browser session design must address CSRF, cookie scope and token handling; native clients will need an appropriate public-client flow. In proxy mode, authenticate the proxy or enforce an equivalent controlled network boundary; reject identity headers from untrusted callers and require the proxy to strip client-supplied copies. Do not allow proxy authentication mode to accidentally be exposed through a bypass route.

Use issuer and subject for identity. Apply DEC-33 to all protected routes, including search, artwork, stream access, history, commands, administration and diagnostics. Production refuses incomplete sign-in configuration. A test can provide a controlled issuer without adding a production authentication switch.

Player identities are separately enrolled and scoped to permitted endpoint actions. Transport authentication is independent of user login and IP address. Support credential revocation and rotation. The precise enrolment and TLS model remains open.

Media access resolves authorised asset identifiers within configured roots. Avoid client-supplied filesystem paths; define safe symlink and traversal behaviour. Protect optional provider integrations and configurable URLs from unintended access to internal services or credentials. Treat tags, artwork, metadata and model outputs as untrusted input. Authorise explicit private endpoint addresses through administrative configuration rather than general-purpose URL fetches. Avoid logging access tokens, API keys or private listening data.

## Configuration, operations and deployment

Linux is the server and native player target. Provide a container image for the server, a systemd-friendly execution model for bare metal and a documented Kubernetes deployment. The first-party player must work on an ARM64 Pi 4B and an x86-64 Linux host; exact supported distributions and packaging are open.

Ship the server and its matching Vite build together in the server image. Exercise the built files through that server in browser scenarios. Package the Linux player separately. It receives authorised execution inputs, controls the output and reports observations. It needs neither the library mount nor database credentials. Keep transport experiments out of the production dependency graph until the operator chooses a binding.

Server deployment should use read-only media mounts, configurable persistent application storage and explicit database connectivity. Avoid host networking and elevated privileges for the server unless a specific optional integration documents the requirement. Configure listen and advertised addresses separately when needed. Discovery traffic is an optional adapter, not a core networking prerequisite.

Configuration has explicit defaults, validation and secret references. Distinguish operator-level settings from user-curated state. Document which settings require a restart and which can change during playback. Avoid requiring a cluster to exercise normal application development.

Use flags with environment equivalents under DEC-23. Read secrets only from the environment or named files. Require database, media and identity settings before listening. An invalid setting reports its name without its value. Restart to pick up changes.

A media root is configured as an absolute path, or as an identifier and a path when the operator moves a known root ([library.md](library.md#media-roots)). Roots are not managed through the API, because a path means something only where the operator mounted it.

Declare readiness once migrations, connection to the database and required configuration have succeeded. Keep the service ready during a storage outage. Bound concurrent probes and full reads independently, allow interactive requests to take priority and isolate work by root. Hold no database transaction while waiting on a media read. Exercise a stalled root while browsing another. Measure actual stall behaviour before choosing stronger process isolation.

Separate catalogue readiness from media availability. Expose scan progress, unavailable sources, negotiation failures, underruns and queue lag with bounded identifiers and no secrets. Distinguish a problem resolving a name from a refused connection, failed authentication, an unsupported output or a stalled file.

Use the [single-server upgrade and recovery contract](#database-upgrades-and-recovery) for both bare metal and Kubernetes. Exercise populated upgrade, failure recovery and restore before changing durable formats.

## Initial technology hypotheses

- Go for server and administrative code (accepted, DEC-02).
- PostgreSQL for durable state, with extensions only when useful (accepted, DEC-02).
- A responsive React and TypeScript web client built with Vite and served by the server (accepted, DEC-09).
- Protobuf schemas served with Connect RPC (accepted, DEC-14).
- ALSA hardware access for the first-party endpoint; investigate other Linux audio paths as needed.
- Established native codecs and DSP libraries, potentially via FFmpeg or smaller purpose-specific libraries. Evaluate codec coverage, integration, licensing, real-time behaviour and exactness.
- Scanning probes and hashes media inside the server process, in Go, with no external program (proposed, DEC-25). This covers reading containers and tags, not decoding audio.
- OCI images and documented Kubernetes configuration; avoid mandatory platform-specific controllers.

The audio engine language, native binding strategy, transport and library choices are open. Do not force a Go implementation of every low-level audio algorithm, nor introduce native complexity into unrelated server domains.

## Verification

Audio and network claims are verified mechanically before they are verified on hardware: a virtual-machine test with an ALSA loopback device and a routed topology is the proposed harness (DEC-12), and the operator performs acceptance on the real endpoints.

Maintain tests that enforce dependency boundaries once implementation exists. Test real domain behaviour through the smallest useful public surface. Include integration tests for storage disappearance, database migration and restore, identity and permission enforcement, routed playback and restart recovery. Establish reproducible performance baselines with realistic library sizes rather than relying on unbounded caching or premature distribution.
