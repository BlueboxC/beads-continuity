# DOX.md — Workspace source relocation

## Purpose

Open explicitly relocated code while preserving the original local Beads workspace identity.

## Ownership

Source-directory admission only. Database discovery, storage, hook activation and migration orchestration remain with their existing owners.

## Local Contracts

- Without `.beads/source-root.json`, retain ordinary source reads. An explicit mapping must be a private regular UTF-8 JSON file, at most 4096 bytes, with exactly version 1 and an absolute `source_root`; reject unknown, duplicate or trailing data.
- Pin a real source directory handle and require its reverse `.beads` symlink or single redirect to the original physical local `.beads`. Refuse foreign database metadata, unavailable targets and redirect chains. Never initialize or open a database.
- Invalid mappings fail closed; never silently choose stale local sources. Readers retain all selected-file symlink, escape, content and provenance checks. Mapping does not renew existing assertions or workspace identity.
- Resolve a source-side Graph Preview stub only when its regular redirect and the private forward mapping select each other. Return the physical local directory to the caller for authority verification and locking. Ordinary redirects retain their existing discovery.

## Work Guidance

Create mappings only after the caller has independently verified a migration. Keep real active databases local when relocating code; source admission alone does not qualify a CLI deployment.

## Verification

- Filesystem regressions cover relocated reads, ordinary fallback without a mapping, foreign/stale/invalid mappings, confinement and pinned directory identity.
- `BEADS_SOURCE_TEST_ROOT` optionally places owned source fixtures on a mounted target while local fixtures remain in the test temporary directory; missing or unusable explicit targets fail the tests. These checks do not prove database or CLI operation.

## Child DOX Index
