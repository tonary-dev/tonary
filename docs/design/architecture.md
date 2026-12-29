# System architecture

**Status:** proposed logical boundaries and runtime strategy, and the working basis for implementation. Technology choices are provisional unless the [decision register](../decisions/README.md) marks them accepted.

## Structure

Start with a modular server and a separately deployable Linux player. Distinguish application state, background processing and the latency-sensitive audio data path. The logical architecture does not imply a separate service for every box.

```mermaid
flowchart TB
    Client[Web and future mobile clients] --> API[Application API]
    IdP[OIDC provider or trusted proxy] --> API
    API --> Domains[Server domain modules]
    Domains --> DB[(Durable application database)]
    Domains --> Jobs[Background jobs]
    Jobs --> Media[(Read-only media roots)]
    Jobs --> Providers[Optional metadata and AI providers]
    Domains --> Playback[Playback coordinator]
    Playback -->|engine API| Pipeline[Playback engine]
    Media --> Pipeline
    Pipeline --> Native[Native Linux player]
    Pipeline --> Adapters[Other playback adapters]
    Native --> Output[Audio output]
    Adapters --> Hardware[External audio equipment]
```

The diagram shows responsibility and data flow. It does not prescribe which host runs each audio stage or which party initiates a network connection. Those details follow the transport and processing design.

## Ownership

| Boundary | Owns | Consumes / exposes |
| --- | --- | --- |
| Media inventory | Roots, scan status, locations, assets and their observations, availability, and which asset a file is | Read-only filesystem; probe results; asset lookup |
| Library and reconciliation | Tracks and the assets that represent them, releases, artists, credits, source claims, resolved metadata, review, manual corrections | Asset changes reported by media inventory; provider adapters; resolved library views |
| Curation | Browse groups, saved rules, playlists, user and shared membership | Library queries and stable musical references |
| Listening history | Observed listen events, attribution, user preferences | Playback events and authenticated user actions |
| Discovery | Candidate generation, features, recommendation policy and ranking | Authorised library views, history and curation queries |
| Playback control | Endpoints, zones, queue execution, sessions, policy and reported state | Playable asset resolution; the playback engine API |
| Playback engine | Decode, processing, encoding, sample/timestamp flow and transport execution | Immutable playback plans and asset access through the engine API; output capabilities |
| Identity and authorisation | Principal mapping, permissions, device trust policy | OIDC or trusted proxy, local roles and device credentials |

These boundaries are starting points, not a required module count. Combine closely related responsibilities when the simpler design retains ownership. Split when behaviour and change patterns demonstrate a real boundary. API handlers translate requests and responses; they do not become a second home for domain rules.

No module should write another module's tables or mutate its owned entities through a shared repository abstraction. Cross-domain queries may use explicit read interfaces or owned read models. Database constraints, transactions and joins are legitimate tools within a modular application; do not create network calls just to simulate module boundaries. Multi-domain transactions, where essential, have a clearly identified application-level orchestrator and documented invariants.

An import or event dependency is a coupling decision. Keep domain contracts narrow and avoid importing a complete subsystem to obtain one DTO, error type or utility. Place abstractions at the boundary that needs them. Use direct calls for immediate operations and durable jobs or events when asynchronous semantics are real requirements.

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

## Playback runtime

Keep the data path independent of metadata provider calls, AI requests and user-interface updates. Playback plans are resolved before execution and refer to authorised media, policy and endpoint capabilities. Stream data with bounded buffers, backpressure and cancellation. DSP or codec failures are propagated to the playback coordinator with meaningful diagnostics.

A playback engine is swappable (REQ-11). Playback control reaches it only through the engine API (DEC-13), several engines can run at once with each zone belonging to one, and an engine runs either in the server process or as a sidecar under the same contract; [playback.md](playback.md) defines the boundary. This is the one module boundary that is a process-capable API from the start; EP-3 still governs the others.

Native code and third-party DSP plugins may need a separate process for crash and resource isolation. Introduce that boundary when implementing plugin hosting or when the runtime demonstrably requires it. Endpoint execution owns hardware access and reports what the hardware path can actually confirm.

## Identity and trust

Support direct OIDC and a trusted authentication proxy as alternatives; direct OIDC with administrator and listener roles comes first (DEC-16), and [identity.md](identity.md) specifies it. In direct mode validate issuer, audience, signature, expiry and relevant flow protections. Browser session design must address CSRF, cookie scope and token handling; native clients will need an appropriate public-client flow. In proxy mode, authenticate the proxy or enforce an equivalent controlled network boundary; reject identity headers from untrusted callers and require the proxy to strip client-supplied copies. Do not allow proxy authentication mode to accidentally be exposed through a bypass route.

Use stable internal principals linked to issuer and subject. Map external groups to explicit application permissions. Every API operation receives an authenticated principal from the first API slice onwards; a development deployment supplies a fixed principal through the same path until an identity adapter exists, so authorisation is never retrofitted. Check authorisation on every relevant operation, including search, artwork, stream access, history and zone commands. Protect administrative and diagnostic APIs. Do not treat a valid OIDC token as permission to administer the installation.

Player identities are separately enrolled and scoped to permitted endpoint actions. Transport authentication is independent of user login and IP address. Support credential revocation and rotation. The precise enrolment and TLS model remains open.

Media access resolves authorised asset identifiers within configured roots. Avoid client-supplied filesystem paths; define safe symlink and traversal behaviour. Protect optional provider integrations and configurable URLs from unintended access to internal services or credentials. Treat tags, artwork, metadata and model outputs as untrusted input. Authorise explicit private endpoint addresses through administrative configuration rather than general-purpose URL fetches. Avoid logging access tokens, API keys or private listening data.

## Configuration, operations and deployment

Linux is the server and native player target. Provide a container image for the server, a systemd-friendly execution model for bare metal and a documented Kubernetes deployment. The first-party player must work on an ARM64 Pi 4B and an x86-64 Linux host; exact supported distributions and packaging are open.

Server deployment should use read-only media mounts, configurable persistent application storage and explicit database connectivity. Avoid host networking and elevated privileges for the server unless a specific optional integration documents the requirement. Configure listen and advertised addresses separately when needed. Discovery traffic is an optional adapter, not a core networking prerequisite.

Configuration has explicit defaults, validation and secret references. Distinguish operator-level settings from user-curated state. Document which settings require a restart and which can change during playback. Avoid requiring a cluster to exercise normal application development.

Settings are command-line flags, and each can also be given as an environment variable (DEC-23). A secret is never a flag value, because arguments are visible to other processes: it comes from the environment or from a file that a setting names. The server validates every setting before it listens and refuses to start on an invalid one, with an error that names the setting and never prints a secret. Every setting has a default except those only the operator can know: where the database is, which directories hold music and, until M2, who the fixed principal is. A setting is read at start and changes with a restart.

A media root is configured as an absolute path, or as an identifier and a path when the operator moves a known root ([library.md](library.md#media-roots)). Roots are not managed through the API, because a path means something only where the operator mounted it.

Expose structured logs, health and readiness checks and useful metrics. The server is ready when it has reached the database and applied its migrations. Readiness does not depend on a media root, a scan or an optional provider, so that an unavailable share degrades the library and does not take the application out of service. Correlate playback session and job identifiers across components. Report queue lag, scan progress, unavailable roots, provider failures, endpoint reachability, underruns and processing errors where measured. Avoid uncontrolled high-cardinality metrics and secret-bearing labels. OpenTelemetry and Prometheus-compatible metrics are candidates, not mandatory early dependencies.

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
