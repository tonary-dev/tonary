# Product vision

**Status:** direction. The binding requirements derived from this vision are the `REQ` entries in the [north star](../north-star.md).

## Purpose

Make a personal music collection easier to understand, more rewarding to explore and more flexible to play.

People who collect music have already made a deliberate investment in finding, buying, ripping and curating it. The software should amplify the value of that collection. Opening the application with no idea what to listen to should be a rewarding experience in its own right.

Tonary combines a rich library, personalised discovery and a controllable audio system. Roon is an important reference for integrated listening and playback. The project is free to choose different data models, interaction patterns and infrastructure wherever those serve the product better. [Silo](https://siloserver.org/) is an inspiration for rethinking a mature product category through coherent architecture and a clear product direction.

## Audience

The initial audience is the technically capable listener with a curated local collection, dedicated playback hardware and a self-hosted Linux environment. The system should work well without specialist networking knowledge, while giving experienced operators the means to configure and diagnose more complex installations.

The initial real-world environment includes a Linux server deployed in Kubernetes, a mounted network music filesystem, a Raspberry Pi 4B with an external audio system and a Bluesound Node 2i. The Pi operating system can be replaced and the Node may eventually be replaced by a Linux NUC. These are acceptance environments, not assumptions that should leak into the domain model.

## The three pillars

### Library intelligence

Ingest existing files in multiple formats, identify recordings and releases, reconcile metadata sources, preserve credits and support manual corrections. Provide user-defined and automatically generated playlists, collections and useful browsing views. Make the accumulated library data portable and recoverable.

Separate the semantics of music from the structure of its storage. A collector should be able to organise their library without renaming directories, rewriting tags or selecting a single universal physical layout.

### Listening and discovery

Help the listener answer "what shall I listen to?" at any point in a session. Support album-oriented listening as a first-class experience alongside playlists, individual tracks and continuous radio.

Make forgotten favourites, unplayed material, collaborations, side projects, musical relationships and unfamiliar corners of the collection easy to surface. Personalise exploration to the listener and their intent, with meaningful controls over novelty and variety.

Artist browsing should reflect how the listener understands a body of work. Preserve factual artistic identities and credits while allowing flexible, overlapping groups for aliases, collaborations and related projects. These are called browse groups in these documents; the public name and interaction model are open (Q-05).

AI is an enabling capability for tagging, reconciliation, grouping and discovery. Its configuration, providers and data use should be controllable. It must earn its place through better outcomes; the product remains useful without it.

### Audio infrastructure

Play music through a range of endpoints and formats, preserve signal integrity where possible and expose an accurate account of every transformation. Support transcoding, DSP, equalisation, convolution, VST plugins, endpoint-specific filters and configurable playback policies. Support zones and ultimately synchronised multi-zone playback with explicitly defined fidelity and timing behaviour.

Make the endpoint connection model compatible with routed networks, VLANs, firewalls, IPv4 and IPv6. Allow explicit addressing and provide useful network and audio diagnostics. Local discovery is a convenience.

## Primary experiences

- **Listen now:** open the application, see several relevant listening options and start music without entering a library-management workflow.
- **Explore:** traverse the collection through albums, credits, artist relationships, browse groups, genres and other relevant dimensions. Search by concrete facts or musical intent.
- **Curate:** inspect ambiguous or incorrect metadata, understand its sources, apply a correction and see its effect on browsing without altering the media.
- **Play:** choose a zone, set a listening policy, manage a queue and see the actual signal path. Understand and resolve failures rather than guessing which part of the system failed.
- **Operate:** deploy the server in a supported Linux environment, connect routed endpoints, configure authentication and inspect service health, ingestion progress and playback quality.

## Scope

The server and first-party native endpoint target Linux. The initial client is a responsive web application. Native iOS and Android clients, remote streaming and offline listening are future product directions, including the use cases served by Roon ARC.

The server supports multiple users and group-based permissions via OIDC, directly or through a trusted identity proxy. A household can share media and playback equipment while retaining individual listening history and preferences.

The source music filesystem is read-only from the application's perspective. User-owned library state is persisted in the application's database. Network-mounted storage is supported without requiring the server to own the NAS or its organisation.

## Initial non-goals

- A commercial streaming catalogue or a mandatory streaming-service subscription.
- Music acquisition, automated downloading, ripping or a general-purpose media manager.
- A mandatory cloud account, hosted AI service or vendor-operated control plane.
- Windows or macOS server builds; a native desktop client is not required initially.
- Simultaneous support for every transport, format, plugin and third-party endpoint at the first release.
- A multi-tenant hosted SaaS architecture as a prerequisite for household multi-user operation.

External catalogues and recommendations may supplement the local collection later. The distinction between discovering a release and having an authorised playable source for it must remain clear.

## Measures of success

Early success means the project is useful enough to use instead of Roon for ordinary listening on a real endpoint. It should scan and play an existing collection without writing to it, offer worthwhile rediscovery, keep playback reliable independently of optional AI and diagnose a failed routed connection.

Longer-term success means fewer tedious metadata corrections, a meaningful reduction in time spent looking for something to play, increased discovery of relevant material, verifiable audio-path behaviour and a system that is maintainable and deployable by its users.

Track these outcomes with representative libraries and listening sessions. Establish performance targets from measurements instead of inventing numeric promises at the outset.
