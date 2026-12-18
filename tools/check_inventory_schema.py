#!/usr/bin/env python3
"""Validate migration on an ephemeral SQLite database, never on inventory volume."""
import sqlite3
from pathlib import Path

sql=Path('migrations/001_inventory.sql').read_text()
con=sqlite3.connect(':memory:')
con.execute('PRAGMA foreign_keys=ON')
con.executescript(sql)
con.executescript(sql)  # idempotent DDL
names={r[0] for r in con.execute("SELECT name FROM sqlite_master WHERE type='table'")}
expected={'schema_migrations','material_instances','instance_metadata','inventory_movements'}
assert expected<=names,(expected-names)
assert con.execute('PRAGMA foreign_keys').fetchone()[0]==1
# Check FK enforcement with synthetic data in memory only.
try:
 con.execute("INSERT INTO instance_metadata VALUES ('123e4567-e89b-42d3-a456-426614174000','test','shelf','2026-01-01T00:00:00Z')")
except sqlite3.IntegrityError:pass
else:raise AssertionError('foreign key was not enforced')
print('WEB-3a.2a SQLite migration dry-run passed (in-memory only).')
