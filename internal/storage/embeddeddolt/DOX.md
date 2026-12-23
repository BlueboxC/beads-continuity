# DOX.md — Embedded Dolt adapter

## Purpose

Own embedded dolt adapter within the fork.

## Ownership

In-process Dolt storage and its lifecycle.

## Local Contracts

Root DOX.md and the parent chain remain binding.

- Local backup restore rehearses native restore and commit with the pinned engine in a disposable directory before replacing the destination. Refuse incompatible backups with their underlying error; do not discard unknown fields. Qualified engine upgrades retain this guard, verify older and newer native backups, subsequent writes/reopen and a second backup/restore, and preserve the prior database/binary recovery set. This costs an additional temporary restore and is not atomic publication or protection against source changes between rehearsal and restore. Readonly/closed stores refuse before creating the rehearsal.

- Embedded open permission failures retain their typed cause as OpenPermissionError. Logical readonly forbids Beads mutations but the driver still needs filesystem write access. Do not change engine retries/locks, relax permissions or classify errors by matching text.
- The Graph Preview activity hook uses shorter pauses between the driver's existing retryable embedded opens. Keep ordinary caller timing, the hook deadline, permission classification and all engine locks. Never retry a capture transaction after opening the engine.

- History compact uses the existing mutating pinned-connection open and its exclusive engine lifetime; head/clean-working-set checks precede branch creation and final reset. Direct SQL on the same borrowed engine is outside this exclusive-writer contract. Existing metadata retention and readonly refusal remain.

- Scoped configuration commit methods alias the existing complete-working-set Commit on this embedded adapter; the CLI epilogue remains the normal per-command owner. Server-only staging and user-KV screening are not inferred for embedded stores.

- Heartbeat shares live-claim validation and row-lock re-arm fencing with native/UOW. Refresh changes only the lease; successful re-arm records a mutation and its history commit. Retained Issue versions require the Graph Preview recorder.

- Metadata-less planning adoption lists only populated, non-symlink database markers; ambiguous sets refuse and selected existing databases are never replaced by a new default.

- ReadProjectSnapshot shares one engine acquisition and readonly transaction across current-generation memories, tasks and dependencies. Borrowed readers expire with the callback; cancellation, nil callbacks and callback errors fail without changing logical roots.

- WithExistingMemories validates an existing current-schema workspace and lends one transaction-scoped memory role. It runs no initialization/migrations; callback errors roll back, readonly roles refuse writes, and changed writable callbacks use the existing version-commit policy. Preserve cancellation, idempotency and indeterminate-commit reporting.

- Dependency readers/counts retain each far end once across durable and optional wisp planes. Durable edge type wins, while dual-resident issue bodies follow existing wisp hydration. Only a typed missing optional wisp table reads as empty; propagate required-table and other read errors. Server iteration shares one read transaction across its joins.

- Classified-read opens carry the invocation migration freeze and suppress the lazy defer-wake write while frozen; omission preserves existing callers. SetCommitIdentity supplies an atomic name/email pair to subsequent DSNs and explicit version commits; empty pairs retain the previous default. This affects future commits only.

- Restore rehearses the selected backup with the embedded engine after literal path and manifest checks. Flatten preserves clone-local foreign keys and working changes when publishing the squashed history.

## Work Guidance

Sync honors the same early refusal for nonempty federation exclusions as the server adapter; never silently send the complete history while an exclusion is requested.

Respect embedded writer and transaction constraints; use disposable stores for tests. SnapshotMemories uses one existing read transaction and lends only Recall/List within its synchronous callback. Do not call outer store operations or retain the reader beyond the callback. Nil callbacks, cancellation and read/callback errors fail without publishing partial results or writing records. Memories.Apply validates keys before opening a transaction, checks every expected value before mutation and atomically writes/deletes through the existing SQL helpers. Equal values skip writes; return counts only after successful commit. No engine-specific lock, schema change or retry layer.

## Verification

- Report SQL regressions exercise the selected dependency tuple with disposable normal/prepared queries, functional/unique indexes and unchanged valid controls. They do not operate on enrolled projects or establish general dialect compatibility.

Use the affected existing checks selected in engdocs/TESTING.md; verify indexed child contracts. Engine qualification retains source-root backup failure propagation and repeated open/close lifecycle regressions with the actual pinned dependency. Native engine diff regressions and isolated backup/history comparisons qualify dependency upgrades separately.

## Child DOX Index
