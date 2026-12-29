# Delivery roadmap

**Status** — Plan. This file owns delivery order and the evidence for each outcome. The [vision](vision.md) sets the long-term direction. The [decision register](../decisions/README.md) says which choices are settled.

## Current focus

**M1 and M2 together, with early experiments for M5.** Work towards one signed-in listener finding a particular edition on a phone and hearing the whole album through one routed Linux player. The first everyday trial uses a Pi 4B and external DAC. The first follow-up is a saved headphone correction profile from M9.

The order below sets priority. Existing milestone identifiers stay stable so links and issue references survive a change of order. A milestone describes an outcome demonstrated by one or more feature epics. A task waits only for work it consumes. A later feature can move forward when it removes an observed obstacle to listening.

## What counts as an MVP

At the first everyday release, someone can sign in, choose an album by name or from a small local selection, play it on an explicitly enrolled endpoint, control it from another client and recover from a disconnection. This works while a rescan runs and with every optional provider disabled. The listener can tell which edition and output they got, what processing occurred and which parts of the signal path are unknown.

Demonstrate that sequence in the target installation. Include an album with continuous transitions, a multi-disc album, two editions with a shared track and a cold start with no history. During ordinary sessions record what required intervention, prompted a return to another player or left the listener unsure. Resolve failures of the stated outcome before declaring the MVP usable. Prioritise other work by what those sessions reveal.

## M0 — Evidence that guides the first release

These experiments run alongside delivery. Each has a named decision and a stopping point.

| Question | Evidence and decision point |
| --- | --- |
| Can a new feature reach the application quickly and reliably? | Run a small synthetic scenario through the production composition and measure the full check twice with warm dependencies. Establish a baseline before multiplying fixtures or processes. |
| How does the server stack handle a first persistent feature? | Use DEC-02 and DEC-14 for one indexed album, an authenticated read and a cancelled scan. Record the cost of adding a state and checking the change. Revisit the stack only if the evidence warrants it. |
| What can be recovered after an upgrade? | Settle Q-03 before the first schema. Exercise a populated upgrade, failed migration and restore before keeping personal data. |
| Can both transport candidates deliver what matters? | Start Q-06 to Q-08 with the same two short lossless tracks, an explicit routed address and a changed or interrupted output. Compare Sendspin and OAAT on the same evidence before fixing the engine contract. |
| What must a queue know about an output? | Rehearse an edit during preloading, a lost reply and reconnect with the two prototypes before freezing M3 progression. Establish the command, state and cancellation facts each needs. |
| What will break as other features arrive? | Trace a second controller, an unassigned room listener, a corrected track with two encodings and a processed output through the proposed ownership boundaries. Settle only decisions that change the next slice. |

## M1 — Find the right edition

Start with the [album experience](../design/web.md#album-experience) and a synthetic read-only root. Find a FLAC album by title or credited artist, see its artwork or a placeholder and inspect the ordered tracks. Publish the first results while import continues. Extend to multiple roots, MP3, unsuccessful probes, rescans, artwork and marked unavailable music. Report unsupported formats. Choose additional formats from observed need.

Bring related releases together in an album view. Inspect track lists and available sources, prefer either or both and correct a grouping without reorganising files. Keep manual choices after restart and import. Protect identities through ordinary retags and unambiguous moves. Preserve distinct editions. Defer speculative matches that would require an unavailable undo path. Include recovery from interrupted work and a way to tell which source failed.

Give releases, tracks and recordings independent identities (DEC-36). Preserve embedded identifiers and use inventory digests to recognise duplicate encoded audio. Demonstrate an optional [recording link](../design/metadata.md#recording-links) across an album and a compilation using synthetic evidence. Import and playback work without identifying a recording.

Preserve bounded [tag observations](../design/metadata.md#tags-as-evidence) and derive typed fields with built-in mappings (DEC-37). Show which source values contributed. Change a built-in mapping in a fixture and recover an unknown field without rereading the media. Check that a repeated field and an unrelated malformed tag survive.

**Exit** — Save a preferred transfer, import another copy and select a different version for inspection without changing that preference. Find the intended edition in the responsive web client while import continues. Interrupt a scan, lose a root, restart and restore the root. Confirm the original references still work and the source tree is unchanged. Repeat on the operator's collection once M2 permits it. Record first useful result, subsequent scan cost and incorrect groupings privately.

## M2 — Share the library safely

Build direct sign-in alongside the first read. Authenticate every product entry point. Map issuer and subject to durable users, apply group roles and distinguish private data from library administration. Use a controlled identity provider in tests. Production configuration has no fixed-user mode.

**Exit** — Two people can reach the same collection. Only an administrator starts scans or sees paths. Signing out prevents further protected reads, including artwork. Restore a populated database with an empty cache and verify identities and permissions. Deploy against read-only mounts with operator approval once these protections hold.

## M3 — Choose and control an album

Use the M1 web client as a controller. Select an output, start an album, pause, resume, seek, skip and inspect the queue from two clients. Show pending intent, observed state and intelligible failure. Store the queue, return paused after restart and keep private history from reported playback. Exercise the first small local recommendation from M6 here.

Use one controlled renderer for fast tests and a working native prototype for integration. Validate the queue handover contract before adding more players. Browser rendering and multi-tab player election follow under DEC-32, DEC-28 and DEC-29. Session transfer can follow independently.

**Exit** — Two clients agree about the selected occurrence and what played. A delayed report after a seek cannot rewind the session. Removing the prepared next entry has a defined audible outcome. A failed start produces no fictitious play. A retry produces no duplicate play.

## M5 — Listen in a real room

Select the transport with the operator from the M0 evidence. Deliver one native Linux path, initially FLAC to integer PCM. Include explicit registration, authenticated device identity, volume safety, strict fidelity, continuous same-format album transitions, route diagnostics and recovery. Start with a single authorised owner for the trial zone. Decide the minimum attribution and control rules under Q-12 before storing room history.

**Automated evidence** — Capture samples at ALSA submission over routed IPv4 and IPv6 without multicast. Detect an altered sample, a gap across a compatible transition, an unsupported strict path, a broken route and a stale reconnect. Exercise source loss separately from route loss. Demonstrate recovery or a precise failure.

**Exit** — The operator demonstrates the MVP sequence above on the real routed Pi and DAC, including a control device on a separate network. Record the verified boundary and downstream unknowns. VM evidence alone leaves this exit open.

## After the everyday trial

Choose the next outcome by the observed cost to listeners and operators. The order within an area can change. The named first follow-up is the exception.

### M9 — Hear the intended correction on the intended output

First, apply a named headphone preset to one output, adjust headroom, bypass it, switch outputs and return to the saved setting. Show the effective chain. Strict playback cannot apply the correction. Confirm the user's desired response against an authorised reference before promising equivalence.

Later consider convolution, third-party processing, synchronised rooms, specialised formats and BluOS or replacement Linux hardware. Each needs an observed use case and its own feasibility evidence.

### M4 — Correct and organise without retagging

Save [playlist snapshots](../design/domain.md#playlist-and-queue-semantics). Save an original release track twice, prefer a remaster and take the original offline. After a rescan and restart both entries must still name the unavailable original. Explicitly replace one occurrence and restore the original. Verify the queue plays the two selected releases in order.

Edit and lock fields, group artists without changing credits and undo decisions. Verify preservation through rescans and relocation. Add MusicBrainz candidates for review under DEC-18 after local edits and their precedence work. Investigate supported migration exports when loss of existing curation prevents adoption.

Let administrators define shared descriptive fields and map source tags. Let listeners classify individual items privately. Demonstrate [reinterpretation and undo](../design/metadata.md#checking-a-mapping-change) with the source offline.

### M6 — Rediscover worthwhile music

The MVP includes one local choice beyond alphabetical browsing. Offer playable albums with a truthful reason, including on first use. Compare time to choose, repeated suggestions and the listener's judgement with browsing. A missing history means that prior listening is unknown.

Expand into relationship exploration, personalisation, intent and album-aware radio when that baseline is useful. Compare optional analysis and AI with the same baseline. Preserve an independent local path.

Explore overlapping genre classifications and [live performances](../design/domain.md#live-sets-and-mixes) as discovery needs emerge. Use two similarly titled live albums and an expanded edition of just one. Find a work in both performances while keeping the albums separate and the encore with its own edition.

### M7 — Use more players and collections reliably

Complete browser playback, broader format coverage and transcoding as needed. Extend recovery and diagnostics to new paths. Add smart playlists, shared and personal groups, trusted-proxy sign-in and finer permissions when demanded. Every earlier slice already owns its failure behaviour and recovery.

### M8 — Reduce correction work

Evaluate provider reconciliation, edition preferences, automatic recording identification, rule-based collections and assisted grouping against the frequency and cost of mistakes and manual work. Consider acoustic fingerprints, work relationships and mastering identification where they resolve observed gaps. Protect manual decisions and support reversal.

Evaluate [suggested mappings](../design/metadata.md#suggested-mappings) for unfamiliar tags against the cost of defining them by hand. Check that a rejected suggestion leaves the library unchanged.

### M10 — Take the collection away from home

Deliver native mobile experiences, authorised remote listening and offline playback once the access, revocation, cache and network policies in Q-13 are settled.
