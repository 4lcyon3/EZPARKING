-- +goose Up
CREATE TABLE maintenance_settings(
  id INTEGER PRIMARY KEY CHECK(id = 1),
  auto_enabled INTEGER NOT NULL DEFAULT 1 CHECK(auto_enabled IN(0,1)),
  interval_minutes INTEGER NOT NULL DEFAULT 60 CHECK(interval_minutes BETWEEN 5 AND 1440),
  keep_copies INTEGER NOT NULL DEFAULT 14 CHECK(keep_copies BETWEEN 1 AND 200),
  backup_on_exit INTEGER NOT NULL DEFAULT 1 CHECK(backup_on_exit IN(0,1)),
  last_attempt_utc TEXT,
  last_success_utc TEXT,
  last_name TEXT,
  last_error TEXT,
  last_audit_count INTEGER NOT NULL DEFAULT 0,
  skipped_count INTEGER NOT NULL DEFAULT 0);

INSERT OR IGNORE INTO maintenance_settings(id) VALUES(1);

-- +goose Down
DROP TABLE IF EXISTS maintenance_settings;