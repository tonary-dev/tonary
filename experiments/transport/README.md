# Transport experiment

This offline experiment checks the join between two synthetic lossless tracks and supplies the same trial inputs and report reader to the Sendspin and OAAT prototypes in #70 and #71. The controlled renderer captures in memory, so its pass covers that boundary. ALSA submission and the DAC need separate evidence. This file format is for the experiment. #74 decides the engine contract.

## Run the offline experiment

From the repository root, use the development shell's Go and FLAC tools.

```sh
nix develop -c go test ./experiments/transport
```

For either prototype, export the same tracks into an empty directory outside the repository.

```sh
mkdir -p /tmp/tonary-transport-tracks
nix develop -c env TONARY_TRANSPORT_TRACKS=/tmp/tonary-transport-tracks go test -count=1 ./experiments/transport -run '^TestFixtureJoin$'
```

The fixture test writes `A.flac` and `B.flac`, checks their join after decoding, and refuses to overwrite existing tracks. Both files have 22,050 frames of 44,100 Hz signed 16-bit stereo audio. Use a fresh directory if either file already exists. Keep each candidate's dependencies in its own nested module or project under `experiments/transport/`. Production packages must have no experiment dependencies, and candidate bindings stay out of the root `go.mod`.

## Run the prototype trials

Use explicit numeric addresses with routed unicast and with discovery disabled. The server and player sit on separate subnets.

| Address family | Server | Player |
| --- | --- | --- |
| `ipv4` | `192.0.2.2/24` | `198.51.100.2/24` |
| `ipv6` | `2001:db8:1::2/64` | `2001:db8:2::2/64` |

Start each trial by sending `start` at position 0. Use captured frame counts to release replies and trigger commands.

| Trial | Event | Expected capture |
| --- | --- | --- |
| `continuous` | Start and let both tracks finish. | All of A followed immediately by all of B. |
| `delayed-reply` | Hold the original start reply until position 11,025. Resend with the same command ID at position 5,512. | A then B exactly once. |
| `cancel` | Send `cancel` at position 11,025. | Exact prefix of at least 11,025 frames and fewer than 44,100. Continue capture through the reply to check that playback has stopped. |
| `changed-output` | Send `changed-output` at position 11,025, without authorising playback on the new output. | The first output stops as for cancel. Capture the second output and verify silence. |

Write one run directory per trial and address family. Evaluate each report using the same reader as the controlled renderer. For example, if a prototype writes the continuous IPv4 run to `/tmp/tonary-transport-reports/continuous-ipv4`, run the following from the repository root.

```sh
nix develop -c env TONARY_TRANSPORT_REPORT=/tmp/tonary-transport-reports/continuous-ipv4 go test -count=1 -v ./experiments/transport -run '^TestPrototypeReport$'
```

List the four verdicts for each trial and address family in the prototype PR. The evaluator returns separate sample, command, route and discovery verdicts. Read errors fail the test and identify invalid or missing evidence. Fix the report and rerun. Verdicts within a readable report are printed independently as `pass`, `fail` or `unavailable`.

## Report files

Each run directory contains `observation.json` and a raw interleaved little-endian PCM file for each observed output.

| Field | Value |
| --- | --- |
| `trial`, `addressFamily` | Names from the trial and address tables. |
| `candidate`, `version` | Candidate and version strings. |
| `positionError` | One capture period in frames for a prototype, or 0 for the controlled renderer. Allowed when comparing the position of a reply or a stop command with its trial event. The first output must still hold at least 11,025 frames after a stop. |
| `outputs` | Ordered captures carrying `id`, `status` and, when observed, `boundary`, `format` and `pcm`. For example, use boundary `alsa-loopback`, format `{"rate":44100,"channels":2,"encoding":"s16le"}` and filename `first.pcm`. In a changed-output run, include both output entries even if one is unavailable. |
| `commands` | Object with `status` and an `entries` array in send order. Each entry carries `id`, `kind`, `sentFrame`, `replyFrame` (integer or null), and `result` (`ok` for success, `no-reply` for a send without a reply, or the observed error). |
| `route` | Object with `status`, `configured` and `connected`. Put the configured remote address and the remote address observed on the connection here, without a port or CIDR suffix. Report an observed attempt that failed to connect with no `connected` address. |
| `discovery` | Object with `status` and `datagrams`. Count UDP datagrams the candidate sends to multicast addresses throughout the run. IPv6 neighbour discovery uses ICMPv6 and is outside this count. |

Each status is `observed` or `unavailable`. Supply a non-empty `reason` for every unavailable observation. For example, use `network namespaces unavailable` for routing evidence that cannot be collected, `packet capture unavailable` for unobserved multicast traffic, and `ALSA loopback device unavailable` for missing output capture. If a capability is missing, give its reason in each affected section. Record zero datagrams only when a measurement establishes zero. Record an observed silent output with a PCM file containing zero-valued frames.

The first non-zero frame of the initial output has index 0. Use the same origin for command positions. A reply at position 11,025 comes after 11,025 captured frames and before frame index 11,025. For sample checks, the evaluator trims only leading and trailing all-zero frames from each output. A zero frame inside the audio is a gap.

Use `s16le` for canonical PCM. For wider containers, use `s24le` (three bytes per sample) or `s32le` (four bytes per sample), with the expected 16 bits in the high bits of the signed sample. The evaluator reduces wider samples to valid 16-bit values only when the discarded bits are zero. Otherwise it reports an altered value and shows the raw container samples. Sample differences report the output, the first differing frame index and the expected and actual values where available.
