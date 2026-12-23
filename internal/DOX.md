# DOX.md — Internal implementation

## Purpose

Own internal implementation within the fork.

## Ownership

Private packages, templates, services and adapters. Storage has its own contract.

## Local Contracts

- Optional source relocation uses workspacesource without moving or opening the local Beads database. Source bytes and durable workspace identity remain separate; reject invalid mappings rather than falling back to stale local files.

Root DOX.md and the parent chain remain binding.

- Dolt server process probes distinguish failed inspection from a confirmed non-Dolt process. Preserve a live pid/port when `ps` fails; Unix EPERM means alive but is not workspace ownership proof. Stop refuses unverifiable or recycled PIDs unless a retained launch handle matches the workspace, PID and port; stop/reap that exact child and preserve state on failure. Adopted processes never acquire this exception.
- On macOS, a newly launched managed Dolt server is ready only after a greeting and bounded `lsof`/`ps` proof that every listed port holder is the child or its descendant. Unknown ownership waits until the configured readiness deadline and fails without publishing pid/port; a proven foreign holder retries only an ephemeral port. Failed startup kills/reaps only its launched child/group. Other platforms retain greeting-based readiness. Existing-server adoption and Stop inspection contracts remain separate.


- Jira pull preserves supported ADF block/inline structure as Markdown through the shared description converter; v2 strings and raw fallbacks remain supported. Rendering is bounded to 1 MiB input, 2 MiB output, depth 64 and 50,000 nodes/marks; exceeding a bound retains the original JSON. Unknown containers retain descendant text. Push still emits plain paragraph ADF and is not a rich-text round trip.

- HTTP event streams revalidate bearer credentials before delivery and around journal reads, including idle and backlog passes. Successful removal terminates the stream; failed token-file reloads retain the last-good token set.
- Terminal Markdown rendering removes raw controls and numeric entities that decode into controls before Glamour parsing; renderer-generated styles and printable entities remain supported.

- OpenTelemetry remains opt-in and separate from removed anonymous usage metrics. Default process resources omit argv, executable paths and account owners; explicit environment attributes remain operator-controlled. Command spans include only the parsed command path and changed flag names. Storage operation metrics carry only the operation name; hook spans carry output byte counts. Console exporters write to stderr, preserving JSON on stdout. Generic error text is a separate surface.

- Recipe SharedPaths explicitly declare section-managed instruction files; other paths retain their existing whole-file ownership semantics.

- AI issue compaction uses the first text response block without reading thinking/redacted contents. Missing/blank text or max_tokens replies fail before compaction; malformed replies do not retry. Existing transport retry and optional audit behavior remain.

- `metrics` owns inert compatibility hooks without collection, transport, queue, machine identifier or process launch. All Dolt version callers reuse the private-cwd/config probe, disabling metrics/update checks without changing operator settings.

- Query lexing decodes UTF-8 while retaining byte offsets and whole-rune backup. Quoted strings preserve consumed bytes, including invalid UTF-8 and unknown escaped bytes; invalid bytes outside quotes are rejected. Numbers and durations use ASCII digits; identifiers allow combining marks after their first character. Literal NUL is rejected, including inside quotes, and is distinct from EOF.

- Metadata-only fallback port discovery reads legacy configuration without migrating it. Diagnostic dialing honors the actual legacy-port precedence. Named runtime ports declare an external lifecycle unless the exact endpoint has a live workspace-owned server; explicit external/shared/remote declarations remain authoritative. This does not change the embedded/proxy storage selector.
- Native target and artifact discovery reads metadata without migration and refuses graph markers, non-native modes and unreadable metadata. Target YAML settings honor the local layer only beside a project config; null/commented-out settings fall through while malformed or unreadable values refuse.
- `beads.HasProjectFiles` exposes the existing local discovery predicate for admission; it never follows redirects or initializes storage. Keep one definition of recognized workspace files.

- Strict readonly shared workspace gates open files read-only; absent ordinary gates yield empty handles without creation. Existing-only proxy/Graph Preview gates still refuse absent files. Existing gates exclude maintenance, empty handles release safely, and exclusive callers retain creation.

- YAML unset validates the proposed edit before writing: refuse multiline, orphaned or collateral changes; absent keys are exact no-ops. Preserve EOF, private user-file permissions and whole-document indentation. Public unset APIs retain error-only results. Collateral validation interns exact path components and alias referent structures across the before/after trees without expanding paths or aliases; retain the64-level limit,anchor identity,empty containers,null and scalar tags. Proposed edits must remain readable by the selected Viper codec when the original was readable. Ordinary empty/null values retain their prior unset behavior.

- Embedded dependency corrections retain explicit main-module pins for both Dolt and its SQL analyzer. View alias identity must survive normal/prepared predicates; preserve existing diff/savepoint behavior and qualify the complete tuple before installation.

- Named infrastructure counts and listings share the existing storage-plane selection; native and UOW counters reload the configured infra vocabulary per named-type request. Bare counts retain durable-only semantics. Formula extraction and substitution agree on padded identifiers and step-note references.

- Shared user-level agent templates apply only in initialized Beads repositories and retain the fork conservative authority profile. Project templates keep their existing wording.

- Tracker bulk reads overlap the stored cursor by five minutes; conflict checks retain the original cursor and provider query precision. Hydration retains provider project identity and configured scope. Direct and proxied UOW issue updates distinguish omitted labels from an explicit empty set and normalize labels. Successful or equivalent pulls refresh the scoped remote fingerprint or clear a stale one; dry runs and failed writes never advance it. Preserve local label edits when the baseline confirms unchanged remote labels, importing other remote fields and leaving the edit eligible for push. Cache and issue writes remain separate.
- Initialized GitHub/GitLab mutation identifiers remain scoped to their configured origin and repository/project. Keep provider-family recognition separate so foreign references are skipped on push rather than recreated. GitLab numeric project IDs resolve their namespaced path once through the configured API before syncing; failed/missing metadata, mismatching numeric IDs and stale configured paths refuse initialization.
- GitLab pull fallback qualifies keys by configured origin and project, and uses unambiguous project-ID/IID identities across renames. Reserve exact matches so two remote issues cannot overwrite one local issue; preview and dependency endpoints share that identity policy. Group links are fetched in each issue's project. Link and epic-child milestone writes require configured-project endpoints; known foreign project links do not satisfy local convergence. Bare-IID shorthand cannot match an arbitrary project's URL. Preserve the configured scheme/installation prefix and local credential routing.

- Remote Dolt endpoints discard local bookkeeping ports, preserve authoritative configured ports over the legacy environment spelling, and use strict legacy parsing. Advice names remote hosts and the specific stale port file; only the sole external declaration suggests returning to managed mode.

- Workspace gates classify unsupported locks separately from contention and refuse both shared and exclusive admission. A writable first-busy check may probe one private sibling; readonly/existing-only paths create nothing and retain their busy behavior. Preserve OS lock authority and never delete a gate.

- Path-parameterized discovery stops at a linked Git worktree or jj secondary root when its main/primary fallback is usable. Git worktree ownership takes precedence over nested jj detection, and an accepted per-worktree redirect takes precedence over the main database fallback. An unrelated parent store cannot win over these fallbacks; ordinary walk-up without one remains unchanged.

- Backend recovery messages name the existing metadata.json or legacy config.json without migration. Unsupported metadata-driven opens refuse before migrating selectors or creating gates.

- Explicit Git-root discovery must not read or mutate the current-directory cache.
- IPv6 loopback is local for classification but never owned by the IPv4-only managed server; preserve remote credentials and TLS server-name normalization.

- Bootstrap may supply its selected server host before metadata publication to the common port resolver. External remote/IPv6 hosts discard local port-file bookkeeping; shared-server and authoritative source precedence remain unchanged.

- Host normalization trims surrounding whitespace before removing IPv6 brackets, shared by address, TLS-name and credential resolution. Missing ports for unmanaged endpoints produce shared configuration advice instead of a port-zero reachability check; managed lifecycle ownership is unchanged.

- Recognized external Dolt binaries and SQL servers below 2.6.0 refuse before startup or schema work. Unknown/custom versions remain advisory; cache hits reapply the current floor. Preserve private-cwd/config, bounded version probes and escaped diagnostics. This policy does not change the embedded dependency tuple.

- GitHub creates a closed local issue, then closes the created remote issue. A failed follow-up retains the created reference and reports a warning. When ContentEqual is provided, the sync engine records a create baseline only after the returned remote fields agree; the next push retries the same reference. Closed GitHub hashes invalidate prior create-only baselines once, preserving open-issue cache behavior. External creation and local reference persistence remain separate operations.

- Shared bounded log output retains one bounded tail, refuses active symlink targets before truncation, serializes writes/rotation and preserves the active file if archiving fails. Direct detached-server rotation remains startup-only; a short-lived caller must not own a long-lived server's output pipes.

- Notion reads default to 50 pages, with a positive local `notion.max_query_pages` / `NOTION_MAX_QUERY_PAGES` override. Retry-After honors cancellation and bounds attempts/waits for read-only query POSTs; never replay an ambiguous create. Notion token lookup stays local.

- YAML replacement uses a same-directory atomic rename, preserves existing mode and intentional symlink destinations, and refuses read-only targets. Windows sharing retries are bounded. Keep existing unset validation and multiline/alias limits.
- Formula loop expansion and conditional filtering validate resulting dependency references before returning steps; preserve original input and distinguish structural errors from lookup fallbacks.

- Dolt CLI fallback requires a live managed endpoint and a matching held engine lock at the resolved physical database directory. Use SQL when the proof is incomplete.

- Remote-cache validation rejects option-shaped URLs and SSH user/host components, including decoded usernames. AI compaction histograms retain fractional milliseconds.

- WorkspaceConfig Settings reject keys over 255 Unicode code points and values over 65,535 bytes before SQL, preserving typed validation/field-length causes. KV, memory and metadata roles retain their own existing capacity and validation.

- Version-marker reconciliation compares dotted release cores, ignoring prerelease/build suffixes. Candidate and release markers replace one another without raising the high-water mark within that release; genuinely older release cores refuse before writes. This is distinct from diagnostic SemVer ordering.

- Sweep live-dependent protection propagates along protecting incoming edges through closed candidates, with a visited set for cycles. Preserve cross-plane reads, protecting edge types and dry-run/execution parity.

## Work Guidance

Tracker adapters share configuration resolution: local integration credentials never query Dolt, including Notion authentication; authenticated tracker endpoints use explicit local YAML/environment. If no local destination exists, a historical nonempty synced endpoint or store failure refuses connection instead of choosing a public default. Ordinary values keep storage-first/environment fallback including store errors. Credential classification also recognizes case and surrounding-space variants without normalizing ordinary stored keys.

Keep orchestration policy outside the issue-tracking core; follow ../engdocs/PROJECT_CHARTER.md.

Use line-local gosec annotations for intentional native directory handles or syscall buffer pointers only after checking descriptor identity or the bounded synchronous buffer contract; do not disable rule categories globally.

## Verification

Use the affected existing checks selected in engdocs/TESTING.md; verify indexed child contracts.

## Child DOX Index

- [gittestenv/DOX.md](gittestenv/DOX.md) — Shared Git fixture startup isolation.

- [storage/DOX.md](storage/DOX.md) — Storage boundary.
- [graphview/DOX.md](graphview/DOX.md) — Shared native offline/live graph viewer.
- [httpapi/DOX.md](httpapi/DOX.md) — HTTP transport and exclusive read-only viewer mode.
- [knowledge/DOX.md](knowledge/DOX.md) — Source-backed project knowledge and offline graph.
- [codeindex/DOX.md](codeindex/DOX.md) — Derived multilingual symbols, static references and index lifecycle.

- [activity/DOX.md](activity/DOX.md) — Bounded observed session/turn journal, distinct from reviewed knowledge.
- [graphpatch/DOX.md](graphpatch/DOX.md) — Bounded ordered graph property patches.

- [legacyimport/DOX.md](legacyimport/DOX.md) — Preview3: bounded decoding of ordinary Beads export records.
- [memorycatalog/DOX.md](memorycatalog/DOX.md) — Preview3: the selected Preview3 Memory Type declarations.
- [memoryquery/DOX.md](memoryquery/DOX.md) — Preview3: bounded typed Memory relationship traversal.
- [typecatalog/DOX.md](typecatalog/DOX.md) — Preview3: fixed Type-family descriptors and selection.
- [typeconstraints/DOX.md](typeconstraints/DOX.md) — Preview3: pure validation of selected Type/Link outcomes.

- [workspacesource/DOX.md](workspacesource/DOX.md) — Explicit relocated source roots with preserved local database identity.
