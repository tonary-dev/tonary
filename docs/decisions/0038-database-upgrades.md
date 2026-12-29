# 0038 — Upgrade one database history before serving

**Status:** proposed decision record. The [register](README.md) governs its use.

- **Decision:** DEC-38
- **Answers:** the migration part of Q-03

## Question

How can one server upgrade a populated library when several owners change their tables independently, and how can an operator safely resume or return to a previous release?

## Context

A rescan cannot reconstruct who chose a transfer or which user owns a correction (REQ-02, REQ-08, EP-5). The server can be replaced while PostgreSQL survives (DEC-02, DEC-10, DEC-21). A partially upgraded database may be intelligible to neither release. Recovery needs a reliable account of what committed (REQ-10, EP-4).

## Alternatives

- A separate migration job can keep schema privileges out of the serving process. It adds another executable or invocation to match to the release, order against shutdown and diagnose on both Linux and Kubernetes. The server would still have to check compatibility.
- Independent version counters let owners merge without coordinating a global number. They leave several possible combinations of installed versions and require a dependency rule for changes that refer to another owner's identifiers.
- One transaction for the entire upgrade would leave the old reader usable on failure. It would hold locks across all skipped releases and repeat every conversion on retry. Supporting overlapping readers instead would require staged changes and a compatibility window for every owner.

## Decision

The listener waits through replacement or loss of the server’s lock connection and resumes playback after restart. The operator deploys one image with its SQL and needs a database recovery point to go back across a format change. On restore the operator runs the target binary in offline restore mode before normal startup. The [upgrade contract](../design/architecture.md#database-upgrades-and-recovery) explains these costs and the exceptional steps after failure.

Use a single append-only order embedded in the Go server. Owners supply their SQL. Startup validates the whole history, commits each pending step with its identifying record and admits readers only at an exact match. This keeps ordering independent of package initialisation and makes the database itself sufficient to decide where to resume.

Compare the pinned manifest against the merged baseline before release. Permit an owner to append a corrected script for a revision that fails on some libraries. Keep the original digest valid for databases that already committed it. This costs a second upgrade case but avoids forcing the affected operator to restore and lose edits.

## Evidence

[Goose's embedded SQL example](https://github.com/pressly/goose#embedded-sql-migrations) shows how a Go binary can carry migrations. [PostgreSQL session locks](https://www.postgresql.org/docs/current/explicit-locking.html#ADVISORY-LOCKS) span transaction boundaries. [Sequence allocation](https://www.postgresql.org/docs/current/functions-sequence.html) illustrates why rollback must not be relied on to undo every possible effect. These are mechanism references. The following is an acceptance example, with illustrative revisions and no measured downtime.

1. At revision 4, two users can open release R and track T. One prefers asset A, the other B. Only the first can start a scan. Save a consistent backup while a session is valid, then revoke it.
2. Inventory and identity both submit revision 5. The combined check refuses the duplicate. After rebase, inventory occupies 5 and identity 6. Upgrade the populated database. Inventory adds an index and commits. Inject a failure after identity has changed rows but before its receipt commits. An independent connection sees the index, the original user rows and receipts through 5. No requests or scans start.
3. The revision 4 binary refuses 5. Remove the fault and restart the revision 6 server. Only 6 runs. Both users retain their identifiers and choices. Restart again and observe no migration writes. If the reply to the commit of 6 was lost, the same inspection on restart distinguishes 5 from 6.
4. Suppose instead that 6 fails every time on two users with the same display name. A corrected release converts them by stable user ID. A database at 5 runs the corrected 6 and records its digest. A database with the original receipt for 6 skips the conversion. Both preserve distinct users and accept the next revision.
5. To return to 4, restore the backup into a fresh database with an empty cache and run `tonary-server --prepare-restore` from the revision 4 image before starting it normally. The old cookie fails. After fresh sign-in, authenticated reads resolve R, T, A and B with the same personal choices and scan permissions under unchanged groups. Artwork regenerates from read-only media. On another copy, the revision 6 image in restore mode applies both steps in order and then clears sessions using the revision 6 schema. Interrupting invalidation requires repeating restore mode before serving.

The [recovery scenario in #57](https://github.com/tonary-dev/tonary/issues/57) owns the restore command and its end-to-end evidence. It exercises the same startup gate as [#7](https://github.com/tonary-dev/tonary/issues/7) and invokes identity's revocation operation. The [deployment instructions in #11](https://github.com/tonary-dev/tonary/issues/11) cover when to run it.

## Consequences

A merge can require renumbering an unpublished contribution. Startup needs permission to alter application objects. An older image alone cannot undo a committed step. Recovery from a backup sacrifices later edits, so continuing forward is preferable when the history is intact. This settles the migration policy. The deployment chooses a compatible backup method and retention period. The Go implementation can use the PostgreSQL driver directly.

## Revisit when

Reconsider a separate job if deployment requires a runtime role without schema privileges. Reconsider the transaction boundary and reader window if a required conversion cannot run transactionally, measured startup prevents timely listening, or DEC-10 changes to allow overlapping servers.
