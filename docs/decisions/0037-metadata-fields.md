# 0037 — Preserve source observations independently of field mappings

**Status:** proposed decision record. The [register](README.md) governs its use.

- **Decision:** DEC-37
- **Answers:** how to extend metadata interpretation while preserving evidence and user decisions under REQ-03, PP-3 and EP-5

## Question

How can Tonary make a collection useful on first import and let an administrator give meaning to unfamiliar tags later?

## Context

Files can carry repeated values, several names for the same property and malformed comments alongside usable tags. A future mapping can recover a useful field from an old observation only if the original information survived ingestion. A listener may already have corrected the field or classified the music privately.

## Alternatives

- Keeping only recognised values simplifies reads. Every missed field requires another probe, which depends on the original file still being available.
- Giving each caller the raw tags preserves flexibility. Search, browsing and playback would each have to interpret conflicting values and respect corrections.
- Making every property configurable lets a mapping change the meaning of track positions, identity evidence or playback controls. Each consumer would need to defend those contracts independently.

## Decision

Inventory retains bounded observations. The library owns [interpretation and reconciliation](../design/metadata.md#tags-as-evidence). Built-in rules supply typed properties on first import. Descriptive fields extend what people can display and search. Curation keeps private classifications attached to the item the listener chose.

Version mappings independently of the parser. Keep the source of each claim and preserve explicit decisions when rebuilding derived values. An administrator can preview and undo a suggested mapping. No listener needs to configure one to play music.

## Evidence

The [synthetic library](../../internal/musicfixture/manifest.go) includes repeated artist values and malformed comments in playable files. These cases illustrate information a single string per name would lose. The [offline mapping scenario](../design/metadata.md#checking-a-mapping-change) specifies the behaviour to demonstrate.

## Consequences

Retaining observations costs storage and requires limits on untrusted input. A mapping change can run without access to the media when the necessary evidence was captured. A parser that needs new bytes still requires a probe. DEC-22 governs provisional library values and DEC-03 governs provider reconciliation.

## Revisit when

Revisit capture limits when measurements show excessive storage cost or repeated probes to recover useful fields. Reconsider a descriptive field when a product operation needs to enforce its meaning.
