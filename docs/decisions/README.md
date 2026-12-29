# Decisions and open questions

**Status:** register. This is the only place a decision's status is recorded; other documents refer to entries by ID.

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
| DEC-01 | Proposed | Modular server, separate native player and selective process isolation. | Keeps initial operations simple while isolating hardware and latency-sensitive work. Validate with the first endpoint playback (M5). |
| DEC-02 | Accepted 2026-12-28 | Go server and PostgreSQL durable storage. | Familiar system-service ecosystem and relational semantics. Confirm deployment, migration and query ergonomics as they are first exercised. |
| DEC-03 | Proposed | Provider observations with canonical reconciliation and user overrides. | Preserves conflicting evidence and intentional edits. Test field and identity conflict cases (M4). |
| DEC-04 | Proposed | Browse groups as projections with explicit membership and optional rules. | Separates presentation from factual credits. Prototype the UI and rule semantics (M4). |
| DEC-05 | Proposed | Native ALSA-based Linux endpoint, using established codec/DSP libraries as appropriate. | Direct access to known hardware output capabilities. Verify actual output negotiation and sample preservation (M5). |
| DEC-06 | Proposed | Versioned, inspectable playback plans and strict fidelity policy. | Makes processing deliberate and testable. Confirm policy and boundary definitions on real audio devices. |
| DEC-07 | Proposed | Database-native search and optional vector extension before adding dedicated stores. | Avoids unnecessary infrastructure. Evaluate search/retrieval quality and resource costs. |
| DEC-08 | Proposed | Recommendation candidate generation and ranking with optional AI for intent and enrichment. | Supports useful local-only behaviour and explainable results. Evaluate against simple baselines (M6). |
| DEC-09 | Accepted 2026-12-28 | The web client is a React single-page application in TypeScript, built with Vite and served as static files by the Go server. | Delivers the listening experience early on the stack with the widest ecosystem; the server stays the only deployed component. |
| DEC-10 | Proposed | Single active server initially; background jobs isolated logically, distributed when needed. | Avoids premature coordination. Define ownership and recovery before enabling multiple active instances. |
| DEC-11 | Accepted 2026-12-28 | Apache-2.0 licence, developed in public at `github.com/tonary-dev/tonary`. | The repository is public under this licence. Every dependency must be compatible with distributing the server and player under Apache-2.0; review provider terms as adapters are added. |
| DEC-12 | Proposed | Verify audio and network claims in a virtual-machine test: an ALSA loopback device captures what the player submits, and a routed IPv4 and IPv6 topology runs with multicast disabled. Hardware acceptance stays a separate operator step. | Gives agents a mechanical oracle for PP-6 and PP-7 without access to real equipment. Validate in M5 that the harness fails when a sample is altered and when the route is broken. |
| DEC-13 | Accepted 2026-12-28 | A playback engine is the whole stack from decoding to delivering audio at its endpoints, including its transport protocol. Playback control reaches an engine only through the engine API (REQ-11). Several engines can run at once and each zone belongs to exactly one. In-process and sidecar deployments implement the same contract and pass the same conformance tests. | Lets an engine be replaced or added without touching library, queue or session logic, and needs no plug-in layer inside an engine. The API's shape and encoding are fixed in M5 from what both prototype engines need. |
| DEC-14 | Accepted 2026-12-28 | The application API is defined in Protobuf and served with Connect RPC; `buf` manages the schemas and generates the Go and TypeScript code. | Schema-first and generated; browsers call it without a translating proxy, server streaming carries events, and the same handlers serve gRPC to future native clients. |
| DEC-15 | Accepted 2026-12-28 | An installation serves one library, built from any number of media roots. Permissions attach to roles and actions, not to libraries or roots. | Matches a household collection spread over several mounts and keeps the first schema simple. Revisit if a real need for separately permissioned collections appears. |
| DEC-16 | Accepted 2026-12-28 | Direct OIDC is the first identity mode, with two roles, administrator and listener, mapped from identity-provider groups by operator configuration. Trusted-proxy mode and finer permissions follow later under REQ-08. | Behaves identically in development, a virtual machine and the cluster, and avoids header-trust pitfalls while the permission surface is small. |
| DEC-17 | Accepted 2026-12-28 | Sessions and queues are built once in playback control. A browser is a kind of zone that fetches audio from an authorised media interface and reports its state; it does not use the engine API. | Web playback arrives before any engine exists, and browsers fit a push-audio engine poorly. Endpoint playback later joins the same sessions and queues. |
| DEC-18 | Accepted 2026-12-28 | MusicBrainz is the first external metadata adapter and arrives with manual curation in M4. It supplies candidates and conflicts for review and never applies changes on its own. | Proves the evidence model (DEC-03) against a real provider early. |
| DEC-19 | Accepted 2026-12-28 | The server is deployed to the operator's Kubernetes cluster against the real library from M1. It has no ingress until authentication exists in M2. | Real-library problems surface while the model is cheap to change. |
| DEC-20 | Proposed | [Persist independent root, asset and track IDs](0020-media-identity.md). Recognise a root from its recorded inventory with nothing placed on the source, publish new files as they are probed, recognise a file by equal bytes or equal encoded audio, keep a track through a replacement at the same location or in the same directory, and fold identities together by alias when evidence arrives. | Exercise mount loss, retags, renames, duplicate copies, better copies and cross-root moves with the fixture. Measure first and repeat scan costs over NFS. |
| DEC-21 | Proposed | PostgreSQL is the only authoritative store. A data directory holds only derivations that can be rebuilt from the database and the media roots. The oldest supported PostgreSQL is the major version in the development shell. | One thing to back up, and a pod can lose its disk. Confirm against the operator's database when the server is first deployed (M1). |
| DEC-22 | Proposed | Until other sources exist, [the library is read from embedded tags](../design/metadata.md): a release is the files of one directory that carry the same album, regrouped as tags change; an artist is a literal credited name, never split; artwork is the embedded or folder picture. | A browsable library with no review step and no guessed identities, whose mistakes are put right by fixing tags. Check the grouping against the fixture and the real collection, and count the albums it splits or merges wrongly (M1). |
| DEC-23 | Proposed | The server is configured by command-line flags with environment equivalents; secrets come from the environment or a named file. Media roots are configuration, not API state. | Few settings, and nothing to mount but a secret. Revisit when a setting needs structure that flags express badly, with role mapping in M2 the first candidate. |
| DEC-24 | Proposed | The web client uses React Router, TanStack Query through the Connect query bindings, and component-scoped plain CSS with shared custom properties. It takes no component library or utility-class framework. | The smallest set that gives addressable views and paged, cached reads, and leaves the look to the product. Revisit the styling choice when the first full listening views exist (M3). |
| DEC-25 | Proposed | Scanning reads containers and tags and computes digests inside the server process, in Go, without an external program. | Keeps every read under the scanner's own bounds and substitution checks, and keeps the image free of a codec suite and its licences (DEC-11). Revisit if a format in the real collection cannot be read reliably this way. |
| DEC-26 | Proposed | The server is the OpenID Connect client and the browser holds only a session cookie. Sessions live in PostgreSQL, last thirty days from sign-in and are renewed when the application is opened after a day; roles are read at sign-in and renewal. No credential for the identity provider is stored. | Tokens stay out of the browser, and images and audio authenticate like everything else. Confirm against the operator's identity provider, and revisit refresh tokens if a group change must take effect sooner than renewal allows (M2). |
| DEC-27 | Proposed | A stream in the API carries the latest state of one small resource, never a log of changes. Large collections are signalled by revision and read by paging. | Reconnecting needs no replay and no gap detection. Confirm that session state stays small enough to resend, and that streams pass the deployment's ingress unbuffered (M3). |
| DEC-28 | Proposed | [A browser zone](../design/sessions.md) is one browser installation for one user, with one session. The server holds intent and the player reports state, fenced by a generation and by the entry a command or report names; the player advances through the queue by itself. Play replaces the queue by default and inserts under a listener's setting, and the replaced queue can be brought back. | Coherent across tabs and devices without the server being on the path between two tracks. Test stale reports, simultaneous edits and reconnection (M3). |
| DEC-29 | Proposed | Browser playback in M3 serves original files, with no transcoding, and the server chooses the representation from what the zone says it can decode. Tracks hand over between two audio elements. | Needs no codec in the server (DEC-25) and plays what browsers decode. Count the formats in the real collection that no browser in use decodes, and spike sample-exact handover before M7. |
| DEC-30 | Proposed | [Listening history](../design/history.md) records plays as facts, idempotent by an identifier the player assigns, and readable by their owner alone. It defines neither a listen nor a skip. | Lets Q-12 be answered later without history recorded for the wrong definition. Confirm that the facts suffice when discovery first reads them (M6). |

## Open questions

| ID | Area | Question / decision criterion |
| --- | --- | --- |
| Q-01 | Name | Confirm the public name and domain. Until then `tonary` is used for the module path, binaries, Protobuf package and image, and stays out of persisted identifiers and stored data so that a rename remains mechanical. |
| Q-03 | Storage | Choose the migration strategy. DEC-20 covers media identity and DEC-21 the storage layout. |
| Q-04 | Library | Decide merge/split semantics, how an artist follows a rename, release groups and recordings, release-edition preferences, provider policies and manual override granularity. DEC-22 covers what is read from tags until then. |
| Q-05 | Browse groups | Select public terminology, default memberships, shared versus personal rules and visual interaction. |
| Q-06 | Audio engine | Choose the player's language, codec libraries, binding strategy, buffer model, processing representation and initial format coverage through measurements (M5). |
| Q-07 | Transport | Choose the protocol between an engine and its remote player. [Sendspin](https://github.com/Sendspin/spec) and [OAAT](https://github.com/Tune-Audio/oaat) are both prototyped in M5 and the choice rests on measured behaviour; a custom protocol is considered only if both fail a requirement. Also settle where decoding happens, connection direction, security/enrolment, reconnect behaviour and sample clock strategy. |
| Q-08 | Fidelity | Verify exactness at named boundaries; define downstream unknowns, DSD and multi-zone correction behaviour. |
| Q-09 | Compatibility | Determine actual BluOS capabilities and which other existing endpoints are worth an engine. |
| Q-10 | DSP | Select plugin host strategy, sandbox boundaries, convolution format, profile semantics and latency compensation. |
| Q-11 | AI | Evaluate local/remote providers, embedding spaces, analysis quality, privacy, resource/cost limits and suggestion policies. |
| Q-12 | User model | Define shared-zone session ownership, listen attribution in a shared zone, what counts as a listen and a skip, collection sharing and fine-grained permission semantics. DEC-28 and DEC-30 cover private browser zones and the facts recorded. |
| Q-13 | Remote clients | Choose authentication, streaming, offline access and revocation behaviour. |
| Q-14 | Performance | Establish representative library sizes, scan/search/playback targets and reproducible benchmarks. |

Q-02 and Q-15 were answered by DEC-14 and DEC-15.

## Decision records

A decision that is expensive to reverse gets a record in this directory, named `NNNN-slug.md` and written from [the template](0000-template.md), and its register entry links to the record. Routine implementation choices stay close to the code. Avoid retroactively describing an experiment as a product requirement, and document deviations from the principles with their rationale and scope.
