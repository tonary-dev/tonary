# Listening, discovery and AI

**Status:** direction for the deliverables that name it in the [roadmap](../product/roadmap.md), chiefly M6. Statements here bind a change only through a `REQ`, a principle or an accepted decision; the rest describes intended behaviour and proposals to validate.

## Product problem

A curated collection can contain thousands of worthwhile albums and still be difficult to navigate when the listener has no specific search query. Alphabetical artist browsing and recently played lists are useful but insufficient. The application should make unfamiliar and forgotten parts of a collection accessible without sacrificing intentional, album-oriented listening.

Discovery is a core listening workflow. Its first surfaces should be useful before sophisticated machine learning is necessary.

Use established [recording links](metadata.md#recording-links) to find what a compilation adds to the collection or avoid repeating a studio recording in radio after playing it from another release. A live performance remains a distinct candidate. Unknown links leave coverage uncertain. Apply repetition rules only to generated choices, preserving deliberate repeats in albums and playlists.

## Experiences

- **Rediscover:** surface underplayed albums, forgotten favourites, recently added music and neglected parts of the collection.
- **Explore relationships:** traverse collaborations, aliases, credits, labels, scenes, influences and user-defined browse groups. Distinguish factual relationships from inferred similarity.
- **Express intent:** search or ask for music using a combination of descriptive language, known artists, technical musical characteristics and exclusions.
- **Radio:** continue from a track, album, artist, group or explicit listening intent with a controllable balance of continuity, novelty and diversity.
- **Discover beyond the collection:** optionally suggest relevant external artists or releases; make it clear which suggestions are unavailable locally and why they appeared.

The home experience should offer actionable choices without requiring a conversation with a chatbot. A user can open an album, inspect the reason it was suggested, play it in a zone, start a session from it or dismiss the suggestion. The initial web UI should use responsive layouts suitable for a phone, laptop and tablet.

## Signals and representations

Candidate signals include library ownership, release and credit relationships, browse groups, explicit likes or dislikes, observed listening history and audio or text analysis. Ownership is a useful prior but does not prove equal interest in every item. Recent plays may reflect a shared room, repeated listening for a particular purpose or somebody else's taste.

Use [resolved fields and personal tags](metadata.md#descriptive-fields-and-personal-tags) within their scope. A listener's label on a transfer can inform that person's choice of source. Keep it out of shared classification suggestions. A search for a work can surface a [live set](domain.md#live-sets-and-mixes) that includes it. Explain the relationship and offer the actual release track.

Audio analysis may derive tempo, rhythm, instrumentation, energy, dynamics or other meaningful features, alongside audio embeddings. Text embeddings may represent descriptions, tags or artist and release context. Keep vector spaces versioned by provider/model, preprocessing, modality and relevant configuration. Do not compare incompatible spaces or silently mix embeddings of different versions. Record provenance and support regeneration.

Embeddings represent similarity under a model. They are one signal, not an authoritative classification of genre or taste. Features such as BPM can be ambiguous; prefer estimates with meaningful limitations over invented precision. Separate factual metadata, computed features and subjective or generated descriptions.

## Recommendation design

Proposed pipeline:

1. Interpret intent and what the user is authorised to see.
2. Generate candidates from several inexpensive sources (rules, metadata relationships, history and similarity when available).
3. Filter unavailable, excluded and unauthorised items as appropriate for the chosen mode.
4. Rank candidates using relevant preference, similarity, novelty, recency and context signals.
5. Apply diversity and repetition constraints, preserving albums or intentional sequences when requested.
6. Return reasons grounded in the actual signals used.

Candidate generation and ranking can begin as plain queries and deterministic rules. Introduce learned ranking or collaborative filtering only with relevant data and demonstrated benefit. Collaborative filtering from other listeners is an optional external signal, subject to consent and availability; a local household need not have enough data for it.

An LLM can parse an intent such as "syncopated, groove-heavy music with less repetition", translate it into bounded query inputs and explain results using supplied evidence. It must not invent locally owned tracks, unsupported musical attributes or fabricated relationships. It should not directly access unrestricted database queries, execute arbitrary tools or mutate library state. Server-side validation and authorisation apply to its outputs.

## Radio and listening profiles

A radio session starts with an explicit seed or intent and produces an evolving queue. Keep user-selected items distinct from generated continuation items. Replenish ahead of playback with bounded work and a deterministic or simple fallback if optional providers fail. A provider outage must not stall the audio data path.

Potential user controls include local-only versus external discovery, degree of novelty, similarity to the seed, artist diversity, album-oriented versus track-oriented listening and explicit exclusions. Save useful combinations as listening profiles. These are product hypotheses; test whether listeners understand the controls and whether they produce observable differences. Avoid presenting arbitrary numeric sliders without a meaningful mapping to behaviour.

When users skip, replace or explicitly reject suggestions, use that feedback with appropriate context. Do not infer a permanent dislike from one skip or force a profile change after a single unusual session. Support history inspection and deletion, preference reset and non-personalised listening. For shared sessions, attribute recommendations and listening events according to an explicit policy.

## AI for library management

AI providers may propose metadata corrections, artist-credit interpretation, browse groups, relationships, summaries and rule-based collections. Proposals include provenance, relevant evidence and the provider/model configuration used. Distinguish unsupported inferences from established facts. The reconciliation or curation module owns acceptance, validation, audit and undo.

Low-risk suggestions may be eligible for configured automatic application after evaluation. Identity merges, destructive changes to curated state or ambiguous matches should require stronger evidence or explicit approval. Never allow generated content to override manual locks. A suggestion to group artists for navigation is not an identity merge.

## Provider configuration and privacy

Support operator-configured providers with secrets kept outside client-visible configuration. The precise provider interfaces should emerge from the first concrete tasks rather than a universal AI abstraction. Capabilities for text generation, audio analysis, embeddings and metadata lookup may have different runtimes and contracts.

Local and remote model execution are valid options. Remote metadata, listening history or audio transfer requires explicit opt-in and a documented data scope. Prefer sending the minimum required evidence; do not upload source audio by default. Enforce resource, rate and cost budgets, timeouts and cancellation. Validate model output against bounded schemas. Treat embedded tags, external descriptions and retrieved text as untrusted input, including possible prompt injection.

Record enough model/configuration information to reproduce or understand generated artifacts. Allow optional providers to be disabled or replaced without losing authoritative library data. No AI integration should be required for ordinary browsing, search or playback.

## Evaluation

Establish a small evaluation corpus before making claims about AI quality. Include artist-credit ambiguity, aliases, collaborations, multiple editions, compilations, unusual tags and albums the listener has not played. Use synthetic fixtures, public-domain or appropriately licensed samples and consented personal evaluation data.

For metadata and grouping measure accepted suggestions, erroneous associations, corrections and the cost of review. Test manual lock preservation, idempotency and undo. Compare against simple non-AI baselines.

For recommendations assess relevance, diversity, catalog coverage, over-repetition, exploration beyond recent history, explanation accuracy and time to choose something to listen to. Keep qualitative listening feedback alongside offline metrics; optimising play duration alone risks producing monotonous recommendations. Test cold-start behaviour, shared histories, deleted history and unavailable assets.

Evaluate changes on fixed fixtures and, where appropriate, held-out listening data with a defined split. Store model and evaluation versions. The objective is better listening and lower curation effort, not a generic AI benchmark score.
