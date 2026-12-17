# DOX.md — Beads Continuity

## Purpose

Own Beads Continuity, the BlueboxC Beads fork, and its development contracts for persistent project context.

## Ownership

Root owns fork policy, public API packages, license, build/version files, small packaging assets and the Child DOX Index. Indexed children own their subtrees. FORK.md describes the public baseline, implemented extensions and verified corrections; docs/core-concepts/fork-continuity.md owns fork onboarding and capability limits.

## Local Contracts

- Read this file and every indexed DOX.md along the target path before edits. A closer contract cannot weaken this framework.
- Keep the DOX hierarchy current after meaningful changes; update affected indexes and remove stale text.
- Preserve upstream attribution and the MIT license. Keep origin pointed at BlueboxC/beads-continuity and upstream at gastownhall/beads.
- Memory Recall and Forget report row existence independently of its value; imported empty memories are found and can be deleted. Empty new content remains rejected.
- Public memory lists support literal case-sensitive user-key prefix inclusion/exclusion, combined with the existing case-insensitive search; empty selectors preserve full-plane behavior. The optional AtomicMemories capability guards and mutates derived generations in one storage transaction; basic Memories callers remain compatible.
- Optional SnapshotMemories lends synchronous read-only MemoryReader callbacks from one existing transaction. Embedded native graph/maintenance reads only the current index generation, preserving retained blobs, human records and history; unsupported adapters retain their full-read path. Native prime reads only the summary manifest beside the non-code memory plane in one snapshot; absent manifests retain the legacy read.
- Use bd for tasks, dependencies and durable facts; record evidence before closing work. Keep private project records out of this public fork.

- Anonymous usage metrics are removed: collectors, machine IDs, queues, upload transports and detached flushers stay absent. Saved settings/environment cannot enable them. Keep legacy metrics commands inert and version diagnostics/managed Dolt version probes local-only. Explicit sync, integrations, downloads and operator-enabled OpenTelemetry retain separate network contracts.

- Public journal rows expose optional actor resolution provenance, not authenticated identity or authority. `journalops.WithActorSource` binds it to a caller actor; absent historical provenance stays absent. Existing issue/audit identity strings and SDK operation signatures remain compatible.

- Public version reconciliation retains release-core comparison for clone-local markers, including candidate/release equivalence and older-release refusal. Diagnostic ordering and destructive legacy recovery have separate contracts.

- Public issueops contexts may bind a read-only ExternalResolver. Missing provider results remain blocked; local selection/claim remains transactional but provider observations are not a distributed transaction.

- Graph Preview is a separate explicit workspace format adapted from versioned-beads/beads. Preserve the ordinary v1.3.1 API, continuity planes and project data. New graph workspaces use the existing Dolt engine and the fork continuity adapter; never convert existing projects implicitly. Human knowledge binds canonical retained Memories through private key pointers; derived code/catalogs and observed activity remain separate projections in that same database.

- Public metadata-driven opens refuse unsupported formats/backends through non-migrating discovery before creating coordination gates or migrating legacy config.json. Error remedies name the existing metadata file; failed opens return an untyped nil storage. Registered extension dispatch remains supported by OpenBestAvailable. It refuses proxied-server workspaces before metadata writes or a fallback open, while preserving the explicit direct-server route with forced server mode and a valid BEADS_DOLT_SERVER_PORT.

- The MySQL network driver uses the retained official v1.10.0 source in `third_party/mysql` plus qualified handshake bounds checks; incomplete greetings return ErrMalformPkt. Root and independent examples select it explicitly. This changes neither the embedded Dolt engine nor database formats.

## Work Guidance

- Prefer the simplest complete implementation and existing extension points. Avoid speculative configuration and dependencies.
- The owner authorizes publishing the verified fork corrections and extensions to BlueboxC/beads-continuity. The owner has authorized the open fork PR #2 and correction comments on upstream issues; other PR creation/reopening and merges require separate authorization; keep project data, installation records and private evidence out of public commits.
- Include every verified correction in this fork and its local installed build without waiting for upstream review. Keep private disclosure and publication approval separate from local fixes.
- The fork objective is continuity: recover project direction, existing modules, verified fixes and their evidence. Use one Beads product and its existing Dolt storage boundary.
- Native baseline is upstream v1.3.1 at c1c4b642ac1c08d8c828007a1c2f96e47e43ef7c. Verified corrections preserve its baseline API; continuity extensions reuse the existing Dolt memory boundary. Keep main available for upstream synchronization and publish fork work on codex/project-continuity.
- Root and independent example Go modules retain the Go 1.27.3 minimum and select Go 1.27.4 for builds with the Dolt v2.7.6 dependency; the Nix overlay pins the same official 1.27.4 compiler source, with a compatible Go1.26 bootstrap and adapted vendor opt-in patch. CI MCP packaging pins uv 0.13.5. Require github.com/klauspost/compress >=1.20.2, golang.org/x/net >=0.61.0, gRPC >=1.83.2 and golang.org/x/crypto >=0.58.0; keep the Anthropic SDK at the qualified 1.83.0 API and align example locks with the root effective dependency graph. SDK upgrades must retain first-text, truncated-response refusal and transport retry/cancellation behavior through local HTTP fixtures. Engine upgrades require isolated old/new native-backup round trips, retained data/history checks and the normal regression/build gates before installation; preserve a matched database/binary recovery set.
- SQL handler execution must preserve branch/loop instruction counters, drain every handler statement and retain the original read error if iterator closure also fails. Session row limits apply after DISTINCT/window evaluation; LATERAL predicates remain in their legal scope. Qualify normal and prepared execution without implying support for multiple procedure result sets.
- SQL and catalog dependency updates preserve existing view/diff/SAVEPOINT protections and typed missing-database handling. Keep driver, engine and analyzer pins explicit in every independent consumer module; do not equate supplied SQL regressions with general dialect compatibility.
- Require go-jose/v4 >=4.1.7 in the root and independent examples. Preserve the default 4096-bit RSA bound and 32 parsed JWS signatures/JWE recipients. Qualify valid 2048/4096-bit keys, JWT/JWK/x5c, protected-header presence and malformed-input refusals. Dolt's v2 JWT module remains separate; the optional configured SPIFFE file path does not prove an active untrusted entry.
- The dependency tuple retains keyless unique-index validation before publication, Unicode-aware IGNORE conversion and generated defaults, non-NULL UNION types, zero-date numeric conversion and integer-compatible booleans. Qualify reported queries and valid controls in normal/prepared execution; no Beads SQL workaround or format migration.
- Global and persisted SQL SET assignments require SYSTEM_VARIABLES_ADMIN or SUPER, including current-privilege checks on retained bound plans. Preserve ordinary session/user assignments, trusted engine initialization and the separate read-only graph-server admission boundary.
- The embedded engine publishes SQL remote/session cleanup after repository-state saving succeeds; a failed removal retains the live remote and matching upstreams. Existing concurrent repository-file write limits remain unchanged.
- Qualified engine merge features preserve logical references and conflict evidence through GC/backup. Unsupported key transformations or conflicting virtual bases refuse explicitly; rollback after feature writes requires matched data and engine preimages.
- The embedded engine follows Dolt v2.7.6 `1dc4f710c87b75f8560d168e8df4fd2bd391834f`, GMS `a5728034101f276c024d3478e9f08b4c5f4bd786` and Vitess `v0.0.0-20261120232051-da8944cd9673` with the maintained fork corrections documented in FORK.md. Root and independent example modules pin the published fork versions and sums. Pin the official embedded Dolt driver `github.com/dolthub/driver/v2 v2.4.2-0.20261021100426-8871684ed91e` in the root and both examples. Each open attempt creates fresh system and status registries, and its sessions share that bundle. Embedded `SET PERSIST` uses the connector’s in-memory configuration. The separate MySQL network path uses the retained `third_party/mysql` source. Keep driver, engine and external CLI versions distinct; recognized external binaries/servers require at least 2.6.0, independently of backup readability. Carry storage fixes in the engine dependency, preserve contributor attribution, and do not enable multi-branch commit options or add core SQL workarounds.
- Preserve the compatible upstream repairs documented in FORK.md, including post-transaction history publication, transitive purge protection, pre-snapshot backup watermark, no-op checkout, managed listener ownership, ancestry-ordered compaction and refusing file remote reset for Git repositories.
- Embedded conflict metadata address walks validate tuple field counts and bounds before decoding JSON. Malformed values return an error; valid and opaque metadata and legacy base-address extraction remain unchanged. Keep the old/new recovery requirement; focused source fixtures do not establish remote admission or GC-worker impact.
- Follow AGENTS.md, AGENT_INSTRUCTIONS.md and engdocs/TESTING.md. Keep manual experiments in disposable directories.

## Preview3 isolation boundary

- This branch implements the pinned PR291 provider and the fork continuity adapter using schema11/generation13. Generation13 preserves the three frozen schema8 informational Types and immutable native dependency ID/thread facts; upstream generation12 is a different format.
- Compatible stable maintenance preserves the ordinary v1.3.1 API and Preview3 schema11/generation13. The embedded engine follows its paired-module and recovery requirements. Existing graph selectors require explicit conversion; ordinary discovery/open never migrates them. Copy qualification never installs or activates a project. Separately authorized installation requires fresh sealed checkpoints, recovery rehearsals and explicit publication receipts.
- Preserve original retained bytes, tokens, Types and Dolt references. Conversion appends new current boundaries and records public-identity mappings; it never rewrites old snapshots or substitutes JSONL interchange for full-history recovery.
- Preview3 HTTP/BDP admits only bounded GET/HEAD reads on the ordinary SQL-server route, with exact public allocation identity and the existing Host/auth controls. History, aliases, HTTP mutation, embedded CLI serving, hot restore and independent graph-clone merge remain refused. Copy qualification never activates real project selectors.
- `engdocs/design/preview3-integration.md` owns preservation, copy-only CLI and recovery gates. Work state belongs in the operator Beads workspace; private project captures and evidence stay outside public Git.

## Verification

- Use the checks selected by engdocs/TESTING.md, including git diff --check. Report unavailable tooling instead of claiming a check passed.
- Verify each Child DOX Index points to an existing file; keep every DOX file reachable from this root.

## Child DOX Index

- [third_party/DOX.md](third_party/DOX.md) — Retained and qualified third-party source modules.

- [cmd/DOX.md](cmd/DOX.md) — Executable entry points.
- [internal/DOX.md](internal/DOX.md) — Internal implementation.
- [backend/DOX.md](backend/DOX.md) — Public backend contracts.
- [docs/DOX.md](docs/DOX.md) — User documentation.
- [engdocs/DOX.md](engdocs/DOX.md) — Engineering guidance.
- [scripts/DOX.md](scripts/DOX.md) — Development and release scripts.
- [integrations/DOX.md](integrations/DOX.md) — External interfaces.
- [plugins/DOX.md](plugins/DOX.md) — Agent plugins.
- [examples/DOX.md](examples/DOX.md) — Usage examples.
- [test/DOX.md](test/DOX.md) — Go contract checks.
- [tests/DOX.md](tests/DOX.md) — Regression and external tests.
- [release-gates/DOX.md](release-gates/DOX.md) — Release qualification.
- [npm-package/DOX.md](npm-package/DOX.md) — npm distribution.
- [.github/DOX.md](.github/DOX.md) — GitHub automation.
- [.beads/DOX.md](.beads/DOX.md) — Project tracking assets.
- [graphops/DOX.md](graphops/DOX.md) — Experimental public graph vocabulary and contributor provenance.
