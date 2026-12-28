# Playback and audio infrastructure

**Status:** direction for the playback work in the [roadmap](../product/roadmap.md): M3 for sessions, queues and browser playback, M5 for the engine and endpoints. The fidelity contract and the routed-network rules restate binding principles (PP-6, PP-7); policies, processing stages and endpoint approaches are proposals or later-milestone scope, and DSP, plugins and synchronisation belong to later work (M9).

## Goals

Reliable, predictable playback with explicit control over signal fidelity, audio processing, endpoint selection and networking. Support Linux audio endpoints and existing networked audio hardware through well-defined capability boundaries.

## Playback control

The playback coordinator owns queue execution and the lifecycle of playback sessions. Each session has a stable identity, queue revision, current item, target zone and requested policy. Separate desired actions from confirmed endpoint state. A successful command submission does not prove that audio is playing.

Define explicit transitions for preparing, playing, paused, seeking, stopping, failed and completed states, as required by the chosen protocol. Prevent stale acknowledgements or audio frames from an earlier seek, track or session from altering current state. Session generations or equivalent fencing are candidates. Mutating operations should have defined retry and concurrency semantics, including queue editing from multiple clients.

Persist useful playback intent and queue state. Specify what happens across server or player restarts. Do not unexpectedly resume audio at an unsafe volume or assume a previous hardware state is still valid. Treat endpoint disappearance, loss of source media and capability changes as recoverable or terminal failures under explicit policies.

## Playback engine boundary

The playback engine executes playback: it decodes, processes and transports audio to endpoints and reports what happened. Playback control owns sessions, queues, zones and policy, and decides what should play. The engine is swappable (REQ-11), so everything between the two passes through one engine API (DEC-13).

An engine is the whole stack from decoding to delivering audio at its endpoints, including its transport protocol. Several engines can run at once, and each zone belongs to exactly one, so an engine for another protocol or device family is a second implementation of the same API rather than a plug-in inside the first. A browser zone is the exception: it belongs to no engine and fetches audio from the authorised media interface (DEC-17), under the same sessions and queues.

The API carries resolved playback plans, authorised access to the assets they name and transport commands into the engine, and capabilities, observed state, signal-path facts and diagnostics out of it. The engine holds no library, queue or user state and reads no application tables; whatever it needs arrives through the API. Playback control in turn knows nothing of codecs, buffers or the endpoint protocol beyond what the API reports.

The same engine runs in two deployments under one contract: inside the server process, or as a sidecar process beside it. The contract therefore assumes neither shared memory nor a shared filesystem view, and every call can fail, time out and be retried as a remote call can. A conformance test suite exercises the contract, and an engine passes it in both deployments. The API's encoding and its in-process binding are open until the two prototype engines in M5 have shown what they need from it.

## Capability model

Endpoint and output capabilities should be observed or declared with provenance. At minimum, represent supported codecs or sample representations, sample rates, valid bit depths, channel layouts, transport limits, control capabilities and relevant timing behaviour. Include the distinction between unknown and unsupported capabilities.

Zones retain stable configuration when hardware is replaced. The first implementation may bind one zone to one output. A later synchronisation group can coordinate multiple zones without making every single-zone session depend on a group scheduler.

## Signal-path planning

A playback plan selects a media representation, output, transport and ordered processing stages. Validate the plan against the source properties, endpoint capabilities and zone policy before starting. Preserve the release context chosen by the user. Prefer the configured asset-selection policy rather than assuming the highest sample rate is always the desired edition.

The plan should report requested and actual formats, channel layouts, processing stages, placement, gain, resampling and any codec changes. Update it if execution differs from negotiation. Mark unverifiable downstream transformations as unknown. Expose it to the client in an intelligible signal-path view with supporting diagnostics.

### Fidelity contract

For unprocessed lossless PCM, bit-exact playback means that decoded sample values, channel order, sample rate and timing order are preserved at a declared boundary. Different container padding, lossless transport encoding or equivalent wider sample representations need not alter valid sample values. Byte equality of compressed files is not the same test.

Define separate assertions for source encoding, decoded samples, transported samples, endpoint output submission and physical output where independently measurable. ALSA hardware PCM can bypass software mixing and format conversion when supported, but submitting samples to a driver does not prove what a downstream DAC or AVR does internally. For lossy source codecs, the decoded signal can be preserved; the original pre-encoding signal cannot be recovered. Native DSD, DoP and PCM conversion need distinct fidelity semantics if supported.

Proposed policies:

| Policy | Behaviour |
| --- | --- |
| Strict bit-exact | Fail with an explanation if the requested sample preservation cannot be established at the defined software boundary. No silent DSP, resampling or lossy conversion. |
| Lossless with permitted transformations | Apply explicitly permitted format conversion, resampling or processing. Report all changes. |
| Configured DSP | Execute the selected processing profile and validate compatibility, clipping risk and resource limits. |
| Adaptive streaming | Permit user-approved encoding and quality trade-offs for constrained clients or networks. |

Volume adjustment, ReplayGain, normalisation, dithering, crossfade and drift correction can change sample values. Describe their effect rather than labelling an altered path bit-exact. Separate hardware volume control from digital sample attenuation where the endpoint can establish that distinction.

## Audio formats and timing

Implement a representative set first, starting with FLAC and integer PCM on native Linux. Add WAV/AIFF, ALAC, common lossy codecs and high-resolution or multichannel formats based on real files and endpoint needs. DSD/SACD-derived media, cue sheets, continuous mixes and unusual channel layouts require explicit test cases and compatibility decisions.

Gapless playback preserves the intended sample boundary between consecutive tracks when their format and policy permit. Account for codec delay and padding, decoder preparation, output continuity and intentional silence. Crossfade is separate and optional. Do not claim universal gapless transitions across incompatible hardware format changes without testing.

Use bounded queues, explicit time bases and sample positions. Avoid using wall clock as the sole playback clock. Independently clocked endpoints require a measured model of drift. A multiroom synchronisation design must state its target error, correction mechanism and trade-offs with exact sample preservation. Avoid promising indefinite sample-perfect synchronisation across independent clocks without a viable clocking mechanism.

## DSP and filters

Support named, versioned processing profiles assignable to zones. Proposed processing stages include parametric EQ, convolution filters (including imported room-correction filters), gain, headroom, channel mapping, delay, crossover, resampling and VST3 plugins. Stage order, placement, sample format, channel mapping and latency are explicit. Start with an ordered chain; introduce a general graph only for real branching or routing requirements.

Represent plugin capability and configuration separately from the playback session. Presets should be portable where the plugin and its format allow. Verify parameter validation, state persistence, plugin latency and sample-rate/channel changes. Treat third-party native plugins as executable code; use an isolated host with bounded resources, controlled filesystem and network access and a defined crash policy. Do not silently bypass a failed configured filter unless the user selected that behaviour.

Validate clipping and headroom where the engine has sufficient information. Maintain clear gain and volume semantics and safe behaviour when changing outputs or restarting. Verify supported plugin licences and Linux/architecture compatibility independently of the SDK licence.

## Native player and transport

The first-party player is a Linux daemon with a narrow responsibility: accept authorised playback sessions, buffer and render audio, report capabilities and observed state, and manage the hardware audio output. It should not depend on the library database or metadata provider logic.

Use a native transport designed for routed IPv4 and IPv6. Explicit endpoint registration and DNS or address configuration must work without mDNS or broadcast. A registered identity survives address changes. Document connection direction, ports, encryption, authentication and failure behaviour. Consider endpoint-initiated connections for deployments with restricted inbound connectivity, but do not commit to a transport before prototyping.

Prefer adopting an open protocol to designing one. [Sendspin](https://github.com/Sendspin/spec) and [OAAT](https://github.com/Tune-Audio/oaat) are the candidates, and M5 prototypes an engine on each and chooses on measured behaviour (Q-07). A custom protocol is considered only if both fail a requirement in this document. Evaluate buffering, cancellation, gapless behaviour, timestamps, reconnect handling, TLS, implementation cost and future synchronisation. Avoid custom UDP reliability or a custom clock protocol unless requirements justify them.

The public client API and the native audio transport serve different needs. A browser or future mobile client can stream audio through a dedicated authorised media interface. Browser playback should not inherit the same bit-exact guarantee as a verified native hardware path.

## External endpoints

| Target | Approach |
| --- | --- |
| Raspberry Pi 4B | Replaceable Linux OS with the native daemon; validate USB DAC output and actual ARM64 resource use. |
| Linux NUC | Native daemon; validate USB/HDMI and multichannel negotiation when required. |
| Bluesound Node 2i | Investigate supported BluOS interfaces and stream behaviour; measure fidelity, gapless transitions and control. |
| Other existing transports | Evaluate UPnP/DLNA, AirPlay or others only when they serve a concrete device or use case. |

Existing open-source media integrations can inform adapter design. Verify actual support on the intended device and respect upstream licences before reuse.

## Network and runtime diagnostics

Expose endpoint identity, resolved and connected address, address family, connection direction, handshake failures and capability negotiation. Report buffer occupancy, underruns, timing and clock estimates, measured throughput and processing latency when meaningful for the selected transport. Distinguish data from inference and unavailable measurements. Surface audio errors such as unsupported rates, inaccessible hardware, failed decode, overload or a crashed plugin.

Provide exportable, bounded diagnostic records with correlated session identifiers and no credentials. Operators should be able to distinguish media I/O stalls, network failure and audio-output problems without relying on a shared L2 packet capture.

## Acceptance tests

- Known integer PCM patterns and lossless fixtures at representative rates and depths; compare valid sample values at declared boundaries. The first declared boundary is the samples submitted to the ALSA hardware device, captured through a loopback device in the test harness (DEC-12).
- Strict-policy rejection when processing or unsupported output formats would alter samples.
- Gapless transitions, repeated queue items, seek cancellation and stale-session rejection.
- Native playback through a routed IPv4 and IPv6 network with multicast disabled.
- Link interruption, server or endpoint restart, slow media reads, bounded buffering and clean recovery or explicit failure.
- DSP reference responses, clipping behaviour, plugin failure and latency reporting as those features are introduced.
- Hardware verification on the Pi and actual audio systems; record limitations for output stages that cannot be independently observed.
