# Decisions and open questions

**Status** — Register. This is the only place that records the status of a decision.

## Identifiers and status

| Prefix | Meaning | Defined in |
| --- | --- | --- |
| `REQ-nn` | Product requirement. Binding. | [north-star.md](../north-star.md) |
| `PP-n`, `EP-n` | Product and engineering principles. Binding. | [north-star.md](../north-star.md) |
| `DEC-nn` | Decision, with a status of proposed, accepted or superseded. | This register |
| `Q-nn` | Open question that has no decision yet. | This register |
| `Mn` | Roadmap deliverable. | [roadmap.md](../product/roadmap.md) |

IDs are never reused or renumbered. When a question is answered it gains a `DEC` entry and its `Q` entry is removed.

An **accepted** decision binds every change. A **proposed** decision is the working basis: build on it, and gather the evidence its entry asks for. Building on an alternative to either needs a change to this register first, in its own pull request. An **open** question blocks only the work that cannot proceed without an answer; that work starts with a spike or a proposed decision, not with an unrecorded choice.

Requirements and principles change only through the north star's own process. Decisions are proposed and changed through the process in [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Decisions

| ID | Status | Decision | Rationale / evidence needed |
| --- | --- | --- | --- |
| DEC-01 | Proposed | [Organise the server by owning feature](../design/architecture.md#application-structure), assemble it in one place and ship it with its web client. Package the native player separately and isolate other processes selectively. | Exercise shared routing and transactional publication in M1 and M2. Validate the player boundary with the first endpoint playback (M5). |
| DEC-02 | Accepted 2026-12-28 | Go server and PostgreSQL durable storage. | Familiar system-service ecosystem and relational semantics. Confirm deployment, migration and query ergonomics as they are first exercised. |
| DEC-03 | Proposed | Provider observations with canonical reconciliation and user overrides. | Preserves conflicting evidence and intentional edits. Test field and identity conflict cases (M4). |
| DEC-04 | Proposed | Browse groups as projections with explicit membership and optional rules. | Separates presentation from factual credits. Prototype the UI and rule semantics (M4). |
| DEC-05 | Proposed | Native ALSA-based Linux endpoint. | Prove sample preservation in the early experiment and measure negotiated output on the Pi in M5. |
| DEC-06 | Proposed | Versioned, inspectable playback plans and strict fidelity policy. | Makes processing deliberate and testable. Confirm policy and boundary definitions on real audio devices. |
| DEC-07 | Proposed | Database-native search and optional vector extension before adding dedicated stores. | Avoids unnecessary infrastructure. Evaluate search/retrieval quality and resource costs. |
| DEC-08 | Proposed | Recommendation candidate generation and ranking with optional AI for intent and enrichment. | Supports useful local-only behaviour and explainable results. Evaluate against simple baselines (M6). |
| DEC-09 | Accepted 2026-12-28 | The web client is a React single-page application in TypeScript, built with Vite and served as static files by the Go server. | Delivers the listening experience early on the stack with the widest ecosystem; the server stays the only deployed component. |
| DEC-10 | Proposed | Single active server initially; background jobs isolated logically, distributed when needed. | Avoids premature coordination. Define ownership and recovery before enabling multiple active instances. |
| DEC-11 | Accepted 2026-12-28 | Apache-2.0 licence, developed in public at `github.com/tonary-dev/tonary`. | The repository is public under this licence. Every dependency must be compatible with distributing the server and player under Apache-2.0; review provider terms as adapters are added. |
| DEC-12 | Proposed | Use routed VM tests with multicast disabled and ALSA loopback capture. The operator verifies the actual device separately. | Build a small negative control during M0 and extend it for M5. |
| DEC-13 | Superseded by DEC-31 | Previously required every engine to run both in the server and as a sidecar under the same API. | Keep execution independent of library and queue decisions. Require a second deployment only for an observed isolation or operational need. |
| DEC-14 | Accepted 2026-12-28 | The application API is defined in Protobuf and served with Connect RPC; `buf` manages the schemas and generates the Go and TypeScript code. | Schema-first and generated; browsers call it without a translating proxy, server streaming carries events, and the same handlers serve gRPC to future native clients. |
| DEC-15 | Accepted 2026-12-28 | An installation serves one library, built from any number of media roots. Permissions attach to roles and actions, not to libraries or roots. | Matches a household collection spread over several mounts and keeps the first schema simple. Revisit if a real need for separately permissioned collections appears. |
| DEC-16 | Accepted 2026-12-28 | Direct OIDC is the first identity mode, with two roles, administrator and listener, mapped from identity-provider groups by operator configuration. Trusted-proxy mode and finer permissions follow later under REQ-08. | Behaves identically in development, a virtual machine and the cluster, and avoids header-trust pitfalls while the permission surface is small. |
| DEC-17 | Superseded by DEC-32 | Previously scheduled browser rendering before endpoint playback. | The first listener uses a browser to control a physical output. |
| DEC-18 | Accepted 2026-12-28 | MusicBrainz is the first external metadata adapter and arrives with manual curation in M4. It supplies candidates and conflicts for review and never applies changes on its own. | Proves the evidence model (DEC-03) against a real provider early. |
| DEC-19 | Superseded by DEC-33 | Previously specified deploying the real library with a fixed principal and no ingress before sign-in. | Assigning a role does not establish caller identity. |
| DEC-20 | Proposed | [Persist root, asset and track identities](0020-media-identity.md). Separate a move of an asset from a change to track identity. | Exercise missing roots, retags and multiple representations through a sequence of scans. Measure false joins and time until references recover. |
| DEC-21 | Proposed | PostgreSQL is the only authoritative store. A data directory holds only derivations that can be rebuilt from the database and the media roots. The oldest supported PostgreSQL is the major version in the development shell. | One thing to back up, and a pod can lose its disk. Confirm against the operator's database when the server is first deployed (M1). |
| DEC-22 | Proposed | Build provisional releases and literal credits from local tags, retaining conflicting observations. Album navigation is governed by DEC-34. | Compare what people browse with the editions they meant to keep distinct. |
| DEC-23 | Proposed | The server is configured by command-line flags with environment equivalents; secrets come from the environment or a named file. Media roots are configuration, not API state. | Few settings, and nothing to mount but a secret. Revisit when a setting needs structure that flags express badly, with role mapping in M2 the first candidate. |
| DEC-24 | Proposed | The web client uses React Router, TanStack Query through the Connect query bindings, and component-scoped plain CSS with shared custom properties. It takes no component library or utility-class framework. | The smallest set that gives addressable views and paged, cached reads, and leaves the look to the product. Revisit the styling choice when the first full listening views exist (M3). |
| DEC-25 | Proposed | Scanning reads containers and tags and computes digests inside the server process, in Go, without an external program. | Keeps every read under the scanner's own bounds and substitution checks, and keeps the image free of a codec suite and its licences (DEC-11). Revisit if a format in the real collection cannot be read reliably this way. |
| DEC-26 | Proposed | The server is the OpenID Connect client and the browser holds only a session cookie. Sessions live in PostgreSQL, last thirty days from sign-in and are renewed when the application is opened after a day; roles are read at sign-in and renewal. No credential for the identity provider is stored. | Tokens stay out of the browser, and images and audio authenticate like everything else. Confirm against the operator's identity provider, and revisit refresh tokens if a group change must take effect sooner than renewal allows (M2). |
| DEC-27 | Proposed | A stream in the API carries the latest state of one small resource, never a log of changes. Large collections are signalled by revision and read by paging. | Reconnecting needs no replay and no gap detection. Confirm that session state stays small enough to resend, and that streams pass the deployment's ingress unbuffered (M3). |
| DEC-28 | Proposed | A browser that renders audio is a private zone. A browser used as a controller need not own a zone. | Prove control from two clients in M3. Defer tab election until browser audio. |
| DEC-29 | Proposed | Browser rendering starts with authorised original files and two audio elements. | Measure which music and transitions fail before adding transcoding. |
| DEC-30 | Proposed | History records idempotent observations, their source and owner. Keep completion and skip interpretations separate. | Check what can be established when reports are late, incomplete or deleted. |
| DEC-31 | Accepted 2026-12-29 | Playback control authorises plans and transitions. An engine executes plans, reports state and owns transport. Choose one production binding after comparing prototypes. | Keep one swappable boundary. Revisit isolation for crash containment, language interoperability or measurable contention. |
| DEC-32 | Accepted 2026-12-29 | One session and queue model serves controllers and renderers. Start with a web controller and a native zone. A browser renderer later pulls authorised media directly. | A remote controller need not play locally. Prove queue progression and stale report handling independently of the output. |
| DEC-33 | Accepted 2026-12-29 | Require real sign-in before serving the collection. Controlled identities exist only inside tests. | A deployment without ingress still needs to establish who made the request. Prove refusal at every protected entry point. |
| DEC-34 | Proposed | [Album views](../design/metadata.md#album-views) group releases by track list independently of catalogue identity. Listeners can correct membership and prefer a track list, a source or both. A queue records the release, ordered sequence and any explicit transfer constraint. | Preserve distinct sources for the same music. Verify that regrouping and changed preferences leave existing queues intact. |
| DEC-35 | Proposed | Use an [inline version selector](../design/web.md#album-experience) with configurable metadata fields. Inspecting a version, playing it once and saving a preference are separate actions. | Keep ordinary play to one action. A change of presentation leaves the underlying choices intact. |
| DEC-36 | Proposed | [Link recordings across releases and save release tracks in playlists](0036-recording-identity.md). A track can play before its recording is known. | A corrected link can improve discovery without changing what a listener saved. Check an album, a remaster and a compilation through removal and restore. |
| DEC-37 | Proposed | [Keep source observations and interpret them through versioned mappings](0037-metadata-fields.md). Separate typed core properties, extensible descriptive fields and private classifications. | A new interpretation can make existing music easier to find without a rescan. Verify reinterpretation and undo with an offline root. |
| DEC-38 | Proposed | [Upgrade PostgreSQL at server startup](0038-database-upgrades.md) from an exact prefix of one embedded history, accepting only listed script variants for each revision. Commit each step with its receipt and serve only at the binary's complete version. | A stopped upgrade can resume without guessing which changes took effect. Exercise independent contributions, a populated failure and restart, refusal by an older reader and recovery without cached data. |

## Open questions

| ID | Area | Question / decision criterion |
| --- | --- | --- |
| Q-01 | Name | Confirm the public name and domain. Until then `tonary` is used for the module path, binaries, Protobuf package and image, and stays out of persisted identifiers and stored data so that a rename remains mechanical. |
| Q-04 | Library | Decide merge/split semantics, how an artist follows a rename, what evidence establishes recording and release group membership, provider policies and manual override granularity. DEC-36 specifies what a recording link means. |
| Q-05 | Browse groups | Select public terminology, default memberships, shared versus personal rules and visual interaction. |
| Q-06 | Audio engine | Compare language, libraries, resource use, deployment cost, buffering and format coverage in the M0 experiments. |
| Q-07 | Transport | Compare Sendspin and OAAT before committing to either. Establish direction, enrolment, security, buffering, clock, reconnect and decoding placement. Consider a custom protocol only if both fail a requirement. |
| Q-08 | Fidelity | Verify exactness at named boundaries; define downstream unknowns, DSD and multi-zone correction behaviour. |
| Q-09 | Compatibility | Determine actual BluOS capabilities and which other existing endpoints are worth an engine. |
| Q-10 | DSP | Which permitted preset source and processing stages reproduce the intended response with enough headroom? Decide whether a plug-in host is needed from the first profile the built-in path cannot express. |
| Q-11 | AI | Evaluate local/remote providers, embedding spaces, analysis quality, privacy, resource/cost limits and suggestion policies. |
| Q-12 | User model | Decide who can control and see a room queue, whose history receives a play, what counts as a listen and a skip, and what can be shared. Resolve the trial case before storing room history. |
| Q-13 | Remote clients | Choose authentication, streaming, offline access and revocation behaviour. |
| Q-14 | Performance | Establish representative library sizes, scan/search/playback targets and reproducible benchmarks. |
| Q-16 | Album browsing | Choose the matching method and default ranking. Decide the scope of shared and personal grouping changes and how to preserve choices across ambiguous regrouping before persistence. Keep the invariants in DEC-34. |
| Q-17 | Transitions | Establish the last point at which an edit can withdraw a prepared transition and the observable result after that point. Compare both prototypes before fixing M3. |

Q-02 and Q-15 were answered by DEC-14 and DEC-15.

Q-03 was answered by DEC-20, DEC-21 and DEC-38.

Q-18 was answered by DEC-35.

## Decision records

A decision that is expensive to reverse gets a record in this directory, named `NNNN-slug.md` and written from [the template](0000-template.md), and its register entry links to the record. Routine implementation choices stay close to the code. Avoid retroactively describing an experiment as a product requirement, and document deviations from the principles with their rationale and scope.
