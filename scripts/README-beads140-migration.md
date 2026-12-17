# Rehearsing the Beads 1.4.0 migration

The fork and upstream reuse migration numbers 0067 and 0068 in the ordinary lane and 0027 and 0028 in the ignored lane. They represent different SQL in each history. In the fork, those steps preserve blocked-parent propagation and journal actor provenance. In the release, they introduce native version history, attribution, wisp revisions and wisp participation generations.

`beads140_lineage.release_projection` returns the SQL for an isolated, restored ordinary candidate. Its inputs are that candidate's table inventory and the two version-to-content-hash ledgers. It requires the complete fork cursors and verifies each of the four disputed hashes. It refuses Preview3 tables and an already archived lane. The SQL archives both complete fork ledgers before exposing the first unrun version in each release lane. The ordinary Beads 1.4.0 migrator owns the subsequent DDL and writes its own hashes.

The source workspace and its matched rollback remain outside the projection. The recipe is for qualification on a disposable restore. Keep Preview3 on its own binding, schema and recovery route.

Run the projection tests from the repository root.

```sh
python3 -B -m unittest discover -s scripts -p 'test_beads140_lineage.py'
```

In the native rehearsal, the official Beads 1.4.0 binary rejected the original fork cursor. It reached ordinary 74 and ignored 31 on the projected restore. Its four release hashes matched their source files. Both fork archive ledgers, a blocked parent and child, an event's actor provenance and the source branch reference survived. The original workspace still read successfully with the original fork binary after a separate write in the migrated candidate.

The release migration bodies are maintained by the [upstream Beads contributors](https://github.com/gastownhall/beads/tree/v1.4.0/internal/storage/schema/migrations). The projection keeps their identities distinct from the existing fork repairs.

## Standalone Dolt and Preview3 verification

Beads 1.4.0 read and wrote the migrated ordinary fixture through an owned Dolt 2.8.4 SQL server. A stopped-server readback confirmed that the write reached that repository. The older fork refused the new cursor and recovered its original data from the matched native checkpoint.

The existing fork CLI recovered a synthetic Preview3 schema 11, generation 13 store from a Dolt 2.7.6 checkpoint in Dolt 2.8.4. Its authority, current records, memory, retained version listing and history reference matched. A later write survived a new 2.8.4 backup and restore, and a separate 2.7.6 restore reproduced the original view. The relocated workspace refused the same authority. These rehearsals qualify the standalone server paths. The embedded Dolt, GMS and Vitess combination requires separate qualification.
