"""Pure unit tests for the v2 migration runner (no database required)."""
import hashlib
import unittest
from pathlib import Path
from unittest.mock import patch

import migrate


class MigrationRunnerTest(unittest.TestCase):
    def test_order_and_checksums(self):
        items = migrate.migrations()
        self.assertEqual([item[0] for item in items], [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25])
        for _, file, digest in items:
            self.assertEqual(digest, hashlib.sha256(Path(file).read_bytes()).hexdigest())

    def test_sql_literal_escape(self):
        self.assertEqual(migrate.quote_literal("a'b"), "'a''b'")

    def test_atomic_migration_includes_ledger_record(self):
        seen = []

        def inspect(sql_file):
            contents = Path(sql_file).read_text(encoding="utf-8")
            seen.append(contents)
            return ""

        with patch.object(migrate, "psql", side_effect=inspect):
            migrate.apply_one(1, Path(__file__).parent.parent / "db" / "migrations" / "0001_platform.sql", "a" * 64)
        self.assertEqual(len(seen), 1)
        text = seen[0]
        self.assertTrue(text.startswith("BEGIN;"))
        self.assertIn("pg_advisory_xact_lock", text)
        self.assertIn("platform.schema_migrations", text)
        self.assertIn("0001_platform.sql", text)
        self.assertTrue(text.rstrip().endswith("COMMIT;"))


if __name__ == "__main__":
    unittest.main()
