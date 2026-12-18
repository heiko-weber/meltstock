-- WEB-3a.2a: initial schema. No sample records and no implicit ID generation.
PRAGMA foreign_keys = ON;
CREATE TABLE IF NOT EXISTS schema_migrations (
 version INTEGER PRIMARY KEY,
 applied_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS material_instances (
 instance_uuid TEXT PRIMARY KEY NOT NULL,
 material_uuid TEXT,
 package_uuid TEXT,
 created_at TEXT NOT NULL,
 CHECK(length(instance_uuid)=36),
 CHECK(material_uuid IS NULL OR length(material_uuid)=36),
 CHECK(package_uuid IS NULL OR length(package_uuid)=36)
);
-- Application metadata are separate from canonical OpenPrintTag identity.
CREATE TABLE IF NOT EXISTS instance_metadata (
 instance_uuid TEXT PRIMARY KEY NOT NULL REFERENCES material_instances(instance_uuid) ON DELETE CASCADE,
 alias TEXT,
 location_label TEXT,
 updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS inventory_movements (
 movement_id INTEGER PRIMARY KEY AUTOINCREMENT,
 instance_uuid TEXT NOT NULL REFERENCES material_instances(instance_uuid) ON DELETE RESTRICT,
 delta_grams REAL NOT NULL,
 reason TEXT NOT NULL,
 occurred_at TEXT NOT NULL,
 CHECK(delta_grams != 0)
);
CREATE INDEX IF NOT EXISTS idx_instances_material ON material_instances(material_uuid);
CREATE INDEX IF NOT EXISTS idx_instances_package ON material_instances(package_uuid);
CREATE INDEX IF NOT EXISTS idx_movements_instance_time ON inventory_movements(instance_uuid, occurred_at);
