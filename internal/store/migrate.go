package store

import "fmt"

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		must_change_password INTEGER NOT NULL DEFAULT 1,
		created_at INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS sessions (
		token_hash TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		expires_at INTEGER NOT NULL,
		created_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions(expires_at);
	CREATE TABLE IF NOT EXISTS settings (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		enabled INTEGER NOT NULL DEFAULT 0,
		interface TEXT NOT NULL DEFAULT '',
		server_ip TEXT NOT NULL DEFAULT '',
		dhcp_mode TEXT NOT NULL DEFAULT 'proxy',
		range_start TEXT NOT NULL DEFAULT '',
		range_end TEXT NOT NULL DEFAULT '',
		gateway TEXT NOT NULL DEFAULT '',
		dns1 TEXT NOT NULL DEFAULT '',
		dns2 TEXT NOT NULL DEFAULT '',
		lease_time_sec INTEGER NOT NULL DEFAULT 3600,
		menu_timeout_sec INTEGER NOT NULL DEFAULT 15,
		updated_at INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE IF NOT EXISTS images (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		distro TEXT NOT NULL DEFAULT '',
		version TEXT NOT NULL DEFAULT '',
		arch TEXT NOT NULL DEFAULT '',
		iso_path TEXT NOT NULL,
		iso_name TEXT NOT NULL,
		iso_size INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'pending',
		error TEXT NOT NULL DEFAULT '',
		kernel_path TEXT NOT NULL DEFAULT '',
		initrd_path TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		image_id INTEGER REFERENCES images(id) ON DELETE RESTRICT,
		kind TEXT NOT NULL DEFAULT 'image',
		kernel_url TEXT NOT NULL DEFAULT '',
		initrd_url TEXT NOT NULL DEFAULT '',
		cmdline TEXT NOT NULL DEFAULT '',
		arch TEXT NOT NULL DEFAULT 'any',
		autoinstall INTEGER NOT NULL DEFAULT 0,
		autoinstall_token TEXT NOT NULL DEFAULT '',
		autoinstall_username TEXT NOT NULL DEFAULT 'ubuntu',
		autoinstall_password_hash TEXT NOT NULL DEFAULT '',
		autoinstall_ssh_key TEXT NOT NULL DEFAULT '',
		autoinstall_hostname TEXT NOT NULL DEFAULT 'openpxe-node',
		enabled INTEGER NOT NULL DEFAULT 1,
		is_default INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_entries_image ON entries(image_id);
	CREATE TABLE IF NOT EXISTS hosts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL DEFAULT '',
		mac TEXT NOT NULL UNIQUE,
		entry_id INTEGER REFERENCES entries(id) ON DELETE SET NULL,
		ip TEXT NOT NULL DEFAULT '',
		note TEXT NOT NULL DEFAULT '',
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS leases (
		mac TEXT PRIMARY KEY,
		ip TEXT NOT NULL,
		hostname TEXT NOT NULL DEFAULT '',
		expires_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_leases_ip ON leases(ip);
	CREATE TABLE IF NOT EXISTS boot_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		mac TEXT NOT NULL DEFAULT '',
		ip TEXT NOT NULL DEFAULT '',
		arch TEXT NOT NULL DEFAULT '',
		event TEXT NOT NULL,
		detail TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_boot_events_created ON boot_events(created_at);
	INSERT OR IGNORE INTO settings (id, updated_at) VALUES (1, 0);`,
	`ALTER TABLE entries ADD COLUMN autoinstall_mirror TEXT NOT NULL DEFAULT '';`,
}

func (s *Store) migrate() error {
	var version int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
