import copy
import unittest

from beads140_lineage import COLLISIONS, fork_archive, release_projection


class ReleaseProjectionTest(unittest.TestCase):
    def setUp(self):
        self.tables = set(COLLISIONS)
        self.ledgers = {
            table: {version: "" for version in range(1, max(pairs) + 1)}
            for table, pairs in COLLISIONS.items()
        }
        for table, pairs in COLLISIONS.items():
            for version, (fork_hash, _) in pairs.items():
                self.ledgers[table][version] = fork_hash

    def test_archives_both_complete_ledgers_before_changing_release_cursors(self):
        plan = release_projection(self.tables, self.ledgers).splitlines()
        self.assertEqual(len(plan), 6)
        self.assertEqual(plan[1], "INSERT INTO beads_compat_fork_schema_migrations SELECT * FROM schema_migrations;")
        self.assertEqual(plan[3], "INSERT INTO beads_compat_fork_ignored_schema_migrations SELECT * FROM ignored_schema_migrations;")
        self.assertEqual(plan[4:], [
            "DELETE FROM schema_migrations WHERE version IN (67, 68);",
            "DELETE FROM ignored_schema_migrations WHERE version IN (27, 28);",
        ])

    def test_rejects_all_four_release_hashes_with_fork_version_numbers(self):
        for table, pairs in COLLISIONS.items():
            for version, (_, release_hash) in pairs.items():
                with self.subTest(table=table, version=version):
                    ledgers = copy.deepcopy(self.ledgers)
                    ledgers[table][version] = release_hash
                    with self.assertRaisesRegex(ValueError, f"{table} version {version}"):
                        release_projection(self.tables, ledgers)

    def test_rejects_lost_cursor_entries_even_at_the_expected_high_water_mark(self):
        del self.ledgers["schema_migrations"][3]
        with self.assertRaisesRegex(ValueError, "complete fork cursor"):
            release_projection(self.tables, self.ledgers)

    def test_rejects_preview3_before_preparing_any_ddl(self):
        with self.assertRaisesRegex(ValueError, "Preview3"):
            release_projection(self.tables | {"GRAPH_PREVIEW_SCOPE"}, self.ledgers)

    def test_rejects_an_existing_archive_or_a_missing_ignored_lane(self):
        with self.assertRaisesRegex(ValueError, "already has"):
            release_projection(self.tables | {fork_archive("ignored_schema_migrations")}, self.ledgers)
        with self.assertRaisesRegex(ValueError, "is missing"):
            release_projection(self.tables - {"ignored_schema_migrations"}, self.ledgers)


if __name__ == "__main__":
    unittest.main()
