# Application API

**Status:** proposed conventions for the application API, and the working basis from M1. They apply PP-9 and DEC-14. The schemas under `proto/` are the reference for individual operations; this document owns what every operation has in common. Sign-in, sessions and what each role may do are in [identity.md](identity.md).

## What this asks of people

A listener never sees the API. An operator sees it in two places: an error names what was refused and why without exposing internals, and a deployment without an identity provider must say so explicitly before the server will answer anyone.

## Services and names

Each owning boundary in [architecture.md](architecture.md#ownership) that has operations gets its own service in the `tonary.v1` package, named for what it serves and not for the screen that calls it. A handler translates between messages and its domain and holds no rule of its own.

Messages use the terms of [domain.md](domain.md). An album in the interface is a `Release` in the API, so that release groups can arrive without renaming anything.

No compatibility is promised until a release is published: the web client is built and served with the server it talks to. Field numbers are still never reused, and a breaking-change check joins `scripts/check` when the first client that ships separately appears.

## Identifiers

Every entity is addressed by an opaque string identifier that the server issued. A client stores and returns identifiers and never parses, constructs or orders by them. An identifier stays valid after its entity is [folded](library.md#folding) into another: a request that names it is answered with the surviving entity, whose own identifier the response carries. No operation accepts a filesystem path, and no response carries one outside the administrator's diagnostic views.

## Principals and authorisation

Every request, Connect or plain HTTP, passes one piece of middleware that establishes a principal before any handler runs, and a request without a principal is refused there. A principal carries a stable internal identifier and a role, administrator or listener (DEC-16).

The owning domain decides whether a principal may perform an action, in the operation that performs it. A handler passes the principal on and does not check roles itself, so that another entry point to the same operation cannot skip the check.

Until M2 there is no sign-in. The server starts only when the operator has named a fixed principal and its role in configuration, and every request is attributed to it through the same middleware. The setting is refused once an identity provider is configured, and the deployment has no ingress while it is in use (DEC-19). From M2 the principal comes from a browser session ([identity.md](identity.md#where-a-principal-comes-from)).

## Reads

A list operation returns pages. The request carries a page size, which the server caps, and an opaque page token; the response carries the next token, absent on the last page. The order of a list is stated in its schema and is total, so that paging through a library that is changing neither repeats nor skips an entry that was present throughout. A token that the server can no longer honour is an invalid argument, and the client starts again.

A read returns what is recorded, with each entry's state in the terms of [library.md](library.md#states). Music that is unavailable is returned and marked, and filtering it out is a parameter, never the default, so that an outage is not mistaken for an empty library. A list for browsing leaves out a release whose tracks are all missing; reading it by identifier still returns it.

## Commands

A command returns the resulting state, not only its acceptance. A command that depends on what the caller saw carries the revision of that state and is refused when the revision is stale. A command that starts long work returns at once with an identifier for the work, and the work's progress is read separately.

A command that a client may retry after a lost response is safe to repeat: it either carries a client-chosen request identifier or is idempotent by its nature.

## Errors

Errors use Connect's codes with these meanings.

| Code | Meaning |
| --- | --- |
| `unauthenticated` | No principal could be established |
| `permission_denied` | The principal may not perform this action |
| `not_found` | No such entity, or none the principal may see |
| `invalid_argument` | The request is malformed, whatever the state of the server |
| `failed_precondition` | The request is well formed and the current state forbids it, a stale revision included |
| `unavailable` | A dependency such as the database or a media root cannot be reached; retrying later may succeed |
| `internal` | A fault in the server |

A message says what was affected and why in terms a person can act on. It never includes a secret, a query, a stack trace or a filesystem path. The detail an operator needs goes to the log under a request identifier that the response also carries.

## Change over time

Scan progress in M1 is read by polling a status operation. From M3, state that changes while a client watches is followed through a server stream, and scan status moves to one then.

A stream carries the latest state of one small resource, never a log of changes for the client to apply in order (DEC-27). Its first message is the current state, and each later message replaces the one before. A client that reconnects after any interruption therefore needs only the next message, and the server may drop intermediate states when it falls behind. A collection too large to resend, such as a queue, is represented in the stream by its revision and read through a paged operation when the revision changes.

Streams are announced inside the server after the transaction that made the change commits. One active server (DEC-10) needs nothing more.

A stream is authorised when it opens and again while it runs, and is closed when the principal it was opened for no longer stands ([identity.md](identity.md#where-a-principal-comes-from)).

## Media and artwork

Artwork, and audio from M3 ([sessions.md](sessions.md#audio-for-a-browser)), are served by plain HTTP `GET` under their own path prefix, because browsers fetch images and media with their own machinery. These requests pass the same middleware and the same authorisation as any operation.

A resource is named by an identifier the API returned and by a rendition chosen from a fixed set. Nothing in the URL is interpreted as a path. An artwork rendition never changes under its URL, since the URL names the digest of its source, and is served as immutable and private to the signed-in browser.
