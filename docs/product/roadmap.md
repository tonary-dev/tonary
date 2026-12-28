# Delivery roadmap

**Status:** plan. This is the only document that says what is built in which order. Deliverable contents are direction, not commitments; the exit conditions say what each must demonstrate.

Deliverables are demonstrable product outcomes, not calendar commitments. Each is built as small vertical slices spanning backend, UI and tests, tracked as GitHub issues, and each leaves the application usable. A research spike answers a specific question and may produce disposable code.

## Current focus

**M0 and M1.** Update this section when the focus moves.

## M0 — Groundwork

Runs alongside M1 and has no user-visible outcome of its own.

- Repository, development shell, `scripts/check`, CI and workflow. Done when CI passes on `main`.
- Protobuf, Connect and React toolchains in the development shell and in `scripts/check` (DEC-09, DEC-14).
- A small representative library fixture with duplicates, awkward credits, conflicting tags, multiple editions and corrupt or unavailable files, generated deterministically from synthetic audio.
- A decision record for the initial media-root, asset and release-track identities and the evidence used to recognise a relocated file (the identity part of Q-03), without implementing a complete knowledge graph.

**Exit:** `scripts/check` builds and tests Go, Protobuf and web code in CI, tests can generate the fixture library, and the identity decision is recorded.

## M1 — Import and browse a library

- Configure several read-only media roots, local or NFS, as one library (DEC-15) and scan representative formats into persistent state. Rescans converge; failures are surfaced; unavailable storage is distinguished from deletion.
- Serve albums, artists, tracks, artwork and scan status through the API. Every operation takes a principal from the start; until M2 a development deployment supplies a fixed one.
- Browse the library in a basic responsive web application.
- Publish an OCI image and a plain Kubernetes manifest, and run it in the cluster against the real library without ingress (DEC-19).

**Exit:** the operator's real collection is scanned from its read-only mounts and can be browsed in the web app. The music files remain unchanged.

## M2 — Users, groups and OIDC

- Sign in through direct OIDC with a browser session; link stable internal principals to issuer and subject (DEC-16).
- Map identity-provider groups to the administrator and listener roles through operator configuration, and enforce them on the server for every read and command.
- Remove the fixed development principal from deployed configurations; the deployment gains its ingress.

**Exit:** two people sign in with their own identities, only an administrator can start scans and manage the library, and unauthenticated requests are refused, including for artwork.

## M3 — Local web playback

- Build sessions and queues in playback control, with the browser as a kind of zone that streams from an authorised media interface and reports its state (DEC-17).
- Play, pause, seek, skip and edit the queue from the web app, with state coherent across tabs and clients. Gapless where the browser allows; browser playback makes no bit-exact claim.
- Record listening events per user as observed playback facts, so that the open definitions of completion and skip (Q-12) can be applied later.

**Exit:** a signed-in user opens the web app, queues albums and listens in the browser, and their listening history reflects what actually played.

## M4 — Library management, tagging and grouping

- Correct album, track and artist metadata by hand, with provenance and locks, stored in the database and never written to source media. Merge and split artists with stronger safeguards than display-field edits.
- Create playlists, and browse groups with explicit membership (DEC-04).
- Add MusicBrainz as the first external adapter: match releases, show candidates and conflicts with their evidence, and apply them only on review (DEC-03, DEC-18).

**Exit:** the user can take poorly tagged material, inspect and improve it, organise artists into browse groups and keep those corrections through rescans and relocation without writing source media.

## M5 — Remote endpoint playback on one device

- Build the verification harness (DEC-12): a virtual-machine test that captures the samples submitted to an ALSA loopback device and runs server and player across a routed IPv4 and IPv6 topology with multicast disabled.
- Prototype two playback engines with their players in that harness, one on Sendspin and one on OAAT, and compare bit-exactness, gapless behaviour, reconnects, authentication and resource use (Q-06, Q-07). The operator chooses; the losing prototype is deleted.
- Fix the playback engine API from what both prototypes needed (DEC-13). The chosen engine passes its conformance tests in the server process and as a sidecar.
- Register an endpoint explicitly, bind it to a zone and play, pause, seek and stop FLAC under the sessions and queues from M3, with a signal-path view.

**Exit:** a known file reaches the virtual machine's audio device bit-exact across a routed network, verified by the harness. Adapting the player to the Raspberry Pi and verifying it on real hardware follows as a separate step led by the operator.

## M6 — Discovery and recommendations

- Provide rediscovery surfaces from the library and listening history: unplayed albums, recently added material and forgotten favourites.
- Add search by intent, and radio sessions with explicit seeds, meaningful novelty and diversity controls and album-aware continuation.
- Evaluate audio analysis, text and audio embeddings and optional model providers against simple baselines (DEC-08, Q-11).
- Measure recommendation relevance, coverage, explanation quality and time to find something to play.

**Exit:** discovery provides repeatable value beyond alphabetical browsing and recent history, including when AI providers are unavailable. Users can control recommendation and privacy settings.

## Later

These follow M6. Their order is not decided, and a piece moves earlier when a concrete need arises.

### M7 — Everyday reliability and operation

- Implement reliable gapless playback for supported formats, persistent queue behaviour and clear recovery after network interruptions or server restarts.
- Add smart-playlist rules and a shared and personal browse group experience.
- Expand format support according to the real library; introduce configurable format selection and required transcoding.
- Deliver the trusted-proxy identity mode and finer group-mapped permissions (REQ-08).
- Document storage configuration, backup and restore, migrations and meaningful diagnostics.

### M8 — Intelligent library

- Reconcile conflicts and relationships across several providers under user-configurable policy, with review and undo.
- Improve duplicate and relocation detection and distinguish recording identity from release editions.
- Expand browse groups and rule-based collections from observed UI needs. Support AI-assisted suggestions with reviewable evidence.
- Establish metadata quality fixtures and evaluate against non-AI baselines.

### M9 — Audio processing and compatibility

- Introduce named DSP profiles, parametric EQ, convolution, channel mapping and resampling in response to real system requirements.
- Validate signal path reporting and strict/processed fidelity policies.
- Prototype isolated VST3 hosting on Linux, including state persistence and failure behaviour. Verify actual plugin compatibility and licensing (Q-10).
- Evaluate a BluOS engine for the Node 2i; implement it if viable, or validate the planned Linux NUC replacement with the native player (Q-09).
- Design and validate synchronised multi-zone playback based on measured clock behaviour and a stated fidelity trade-off. Expand multichannel and specialised audio format support.

### M10 — Mobile and remote listening

- Provide native iOS and Android clients for remote control and personal listening.
- Implement authorised remote streaming, configurable bandwidth-aware transcoding and reliable reconnection (Q-13).
- Add offline downloads to authorised devices with explicit cache/storage policy and a designed offline authentication model.
- Support platform playback controls, background playback and other mobile integrations as required.

### Migration from Roon

Investigate lawful, available exports of Roon playlists, metadata corrections and listening history; no undocumented database dependency in the core product.

## Release discipline

Do not commit to deliverable-wide feature completeness at the expense of a usable slice. Each implemented feature includes tests of its domain rules and realistic failure cases. Measure baseline behaviour before optimisation. A research spike has an explicit question and an exit decision, rather than indefinite speculative implementation.
