package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/linuxsuren/open-pxe/internal/model"
	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) DB() *sql.DB { return s.db }

func unix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func fromUnix(v int64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(v, 0).UTC()
}

// Settings

func (s *Store) Settings() (model.Settings, error) {
	var st model.Settings
	var updated int64
	var enabled int
	err := s.db.QueryRow(`SELECT id, enabled, interface, server_ip, dhcp_mode, range_start, range_end,
		gateway, dns1, dns2, lease_time_sec, menu_timeout_sec, updated_at FROM settings WHERE id = 1`).
		Scan(&st.ID, &enabled, &st.Interface, &st.ServerIP, &st.DHCPMode, &st.RangeStart, &st.RangeEnd,
			&st.Gateway, &st.DNS1, &st.DNS2, &st.LeaseTimeSec, &st.MenuTimeoutSec, &updated)
	if err != nil {
		return st, err
	}
	st.Enabled = enabled == 1
	st.UpdatedAt = fromUnix(updated)
	return st, nil
}

func (s *Store) SaveSettings(st model.Settings) error {
	enabled := 0
	if st.Enabled {
		enabled = 1
	}
	_, err := s.db.Exec(`UPDATE settings SET enabled = ?, interface = ?, server_ip = ?, dhcp_mode = ?,
		range_start = ?, range_end = ?, gateway = ?, dns1 = ?, dns2 = ?, lease_time_sec = ?,
		menu_timeout_sec = ?, updated_at = ? WHERE id = 1`,
		enabled, st.Interface, st.ServerIP, st.DHCPMode, st.RangeStart, st.RangeEnd, st.Gateway,
		st.DNS1, st.DNS2, st.LeaseTimeSec, st.MenuTimeoutSec, unix(time.Now()))
	return err
}

// Users

func (s *Store) UserCount() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *Store) CreateUser(username, passwordHash string, mustChange bool) (model.User, error) {
	must := 0
	if mustChange {
		must = 1
	}
	now := time.Now().UTC()
	res, err := s.db.Exec(`INSERT INTO users (username, password_hash, must_change_password, created_at)
		VALUES (?, ?, ?, ?)`, username, passwordHash, must, unix(now))
	if err != nil {
		return model.User{}, err
	}
	id, _ := res.LastInsertId()
	return model.User{ID: id, Username: username, PasswordHash: passwordHash, MustChangePassword: mustChange, CreatedAt: now}, nil
}

func scanUser(row interface{ Scan(...any) error }) (model.User, error) {
	var u model.User
	var must int
	var created int64
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &must, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u, ErrNotFound
		}
		return u, err
	}
	u.MustChangePassword = must == 1
	u.CreatedAt = fromUnix(created)
	return u, nil
}

func (s *Store) UserByUsername(username string) (model.User, error) {
	return scanUser(s.db.QueryRow(`SELECT id, username, password_hash, must_change_password, created_at
		FROM users WHERE username = ?`, username))
}

func (s *Store) UserByID(id int64) (model.User, error) {
	return scanUser(s.db.QueryRow(`SELECT id, username, password_hash, must_change_password, created_at
		FROM users WHERE id = ?`, id))
}

func (s *Store) UpdateUserPassword(id int64, hash string) error {
	_, err := s.db.Exec(`UPDATE users SET password_hash = ?, must_change_password = 0 WHERE id = ?`, hash, id)
	return err
}

// Sessions

func (s *Store) CreateSession(tokenHash string, userID int64, expires time.Time) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`,
		tokenHash, userID, unix(expires), unix(now))
	return err
}

func (s *Store) SessionUser(tokenHash string) (model.User, error) {
	return scanUser(s.db.QueryRow(`SELECT u.id, u.username, u.password_hash, u.must_change_password, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`, tokenHash, unix(time.Now())))
}

func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (s *Store) DeleteUserSessions(userID int64) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func (s *Store) CleanupSessions() error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, unix(time.Now()))
	return err
}

// Images

const imageColumns = `id, name, distro, version, arch, iso_path, iso_name, iso_size, status, error,
	kernel_path, initrd_path, created_at, updated_at`

func scanImage(row interface{ Scan(...any) error }) (model.Image, error) {
	var img model.Image
	var created, updated int64
	err := row.Scan(&img.ID, &img.Name, &img.Distro, &img.Version, &img.Arch, &img.ISOPath, &img.ISOName,
		&img.ISOSize, &img.Status, &img.Error, &img.KernelPath, &img.InitrdPath, &created, &updated)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return img, ErrNotFound
		}
		return img, err
	}
	img.CreatedAt = fromUnix(created)
	img.UpdatedAt = fromUnix(updated)
	return img, nil
}

func (s *Store) CreateImage(img model.Image) (model.Image, error) {
	now := time.Now().UTC()
	res, err := s.db.Exec(`INSERT INTO images (name, distro, version, arch, iso_path, iso_name, iso_size,
		status, error, kernel_path, initrd_path, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		img.Name, img.Distro, img.Version, img.Arch, img.ISOPath, img.ISOName, img.ISOSize,
		img.Status, img.Error, img.KernelPath, img.InitrdPath, unix(now), unix(now))
	if err != nil {
		return img, err
	}
	img.ID, _ = res.LastInsertId()
	img.CreatedAt, img.UpdatedAt = now, now
	return img, nil
}

func (s *Store) GetImage(id int64) (model.Image, error) {
	return scanImage(s.db.QueryRow(`SELECT `+imageColumns+` FROM images WHERE id = ?`, id))
}

func (s *Store) UpdateImage(img model.Image) error {
	_, err := s.db.Exec(`UPDATE images SET name = ?, distro = ?, version = ?, arch = ?, iso_path = ?,
		iso_name = ?, iso_size = ?, status = ?, error = ?, kernel_path = ?, initrd_path = ?, updated_at = ?
		WHERE id = ?`, img.Name, img.Distro, img.Version, img.Arch, img.ISOPath, img.ISOName, img.ISOSize,
		img.Status, img.Error, img.KernelPath, img.InitrdPath, unix(time.Now()), img.ID)
	return err
}

func (s *Store) DeleteImage(id int64) error {
	_, err := s.db.Exec(`DELETE FROM images WHERE id = ?`, id)
	return err
}

func (s *Store) ListImages() ([]model.Image, error) {
	rows, err := s.db.Query(`SELECT ` + imageColumns + ` FROM images ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Image, 0)
	for rows.Next() {
		img, err := scanImage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, img)
	}
	return out, rows.Err()
}

func (s *Store) CountImages() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM images`).Scan(&n)
	return n, err
}

// Entries

const entryColumns = `e.id, e.name, e.image_id, e.kind, e.kernel_url, e.initrd_url, e.cmdline, e.arch,
	e.autoinstall, e.autoinstall_token, e.autoinstall_username, e.autoinstall_password_hash,
	e.autoinstall_ssh_key, e.autoinstall_hostname, e.autoinstall_mirror, e.enabled, e.is_default,
	e.created_at, e.updated_at, COALESCE(i.name, '')`

func scanEntry(row interface{ Scan(...any) error }) (model.Entry, error) {
	var e model.Entry
	var imageID sql.NullInt64
	var autoinstall, enabled, isDefault int
	var created, updated int64
	var imageName string
	err := row.Scan(&e.ID, &e.Name, &imageID, &e.Kind, &e.KernelURL, &e.InitrdURL, &e.Cmdline, &e.Arch,
		&autoinstall, &e.AutoinstallToken, &e.AutoinstallUsername, &e.AutoinstallPasswordHash,
		&e.AutoinstallSSHKey, &e.AutoinstallHostname, &e.AutoinstallMirror, &enabled, &isDefault,
		&created, &updated, &imageName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e, ErrNotFound
		}
		return e, err
	}
	if imageID.Valid {
		e.ImageID = &imageID.Int64
	}
	e.Autoinstall = autoinstall == 1
	e.Enabled = enabled == 1
	e.IsDefault = isDefault == 1
	e.ImageName = imageName
	e.CreatedAt = fromUnix(created)
	e.UpdatedAt = fromUnix(updated)
	return e, nil
}

func (s *Store) CreateEntry(e model.Entry) (model.Entry, error) {
	now := time.Now().UTC()
	autoinstall, enabled, isDefault := boolInt(e.Autoinstall), boolInt(e.Enabled), boolInt(e.IsDefault)
	res, err := s.db.Exec(`INSERT INTO entries (name, image_id, kind, kernel_url, initrd_url, cmdline, arch,
		autoinstall, autoinstall_token, autoinstall_username, autoinstall_password_hash, autoinstall_ssh_key,
		autoinstall_hostname, autoinstall_mirror, enabled, is_default, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.Name, nullInt64(e.ImageID), e.Kind, e.KernelURL, e.InitrdURL, e.Cmdline, e.Arch,
		autoinstall, e.AutoinstallToken, e.AutoinstallUsername, e.AutoinstallPasswordHash, e.AutoinstallSSHKey,
		e.AutoinstallHostname, e.AutoinstallMirror, enabled, isDefault, unix(now), unix(now))
	if err != nil {
		return e, err
	}
	e.ID, _ = res.LastInsertId()
	e.CreatedAt, e.UpdatedAt = now, now
	return e, nil
}

func (s *Store) UpdateEntry(e model.Entry) error {
	autoinstall, enabled, isDefault := boolInt(e.Autoinstall), boolInt(e.Enabled), boolInt(e.IsDefault)
	_, err := s.db.Exec(`UPDATE entries SET name = ?, image_id = ?, kind = ?, kernel_url = ?, initrd_url = ?,
		cmdline = ?, arch = ?, autoinstall = ?, autoinstall_token = ?, autoinstall_username = ?,
		autoinstall_password_hash = ?, autoinstall_ssh_key = ?, autoinstall_hostname = ?,
		autoinstall_mirror = ?, enabled = ?, is_default = ?, updated_at = ? WHERE id = ?`,
		e.Name, nullInt64(e.ImageID), e.Kind, e.KernelURL, e.InitrdURL, e.Cmdline, e.Arch,
		autoinstall, e.AutoinstallToken, e.AutoinstallUsername, e.AutoinstallPasswordHash, e.AutoinstallSSHKey,
		e.AutoinstallHostname, e.AutoinstallMirror, enabled, isDefault, unix(time.Now()), e.ID)
	return err
}

func (s *Store) GetEntry(id int64) (model.Entry, error) {
	return scanEntry(s.db.QueryRow(`SELECT `+entryColumns+` FROM entries e LEFT JOIN images i ON i.id = e.image_id WHERE e.id = ?`, id))
}

func (s *Store) GetEntryByToken(token string) (model.Entry, error) {
	return scanEntry(s.db.QueryRow(`SELECT `+entryColumns+` FROM entries e LEFT JOIN images i ON i.id = e.image_id WHERE e.autoinstall_token = ?`, token))
}

func (s *Store) ListEntries() ([]model.Entry, error) {
	rows, err := s.db.Query(`SELECT ` + entryColumns + ` FROM entries e LEFT JOIN images i ON i.id = e.image_id ORDER BY e.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Entry, 0)
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) DeleteEntry(id int64) error {
	_, err := s.db.Exec(`DELETE FROM entries WHERE id = ?`, id)
	return err
}

func (s *Store) CountEntries() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM entries`).Scan(&n)
	return n, err
}

func (s *Store) CountEntriesByImage(imageID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM entries WHERE image_id = ?`, imageID).Scan(&n)
	return n, err
}

func (s *Store) ClearDefaultEntries(exceptID int64) error {
	_, err := s.db.Exec(`UPDATE entries SET is_default = 0 WHERE id != ?`, exceptID)
	return err
}

// Hosts

const hostColumns = `h.id, h.name, h.mac, h.entry_id, h.ip, h.note, h.enabled, h.created_at, h.updated_at,
	COALESCE(e.name, '')`

func scanHost(row interface{ Scan(...any) error }) (model.Host, error) {
	var h model.Host
	var entryID sql.NullInt64
	var enabled int
	var created, updated int64
	var entryName string
	err := row.Scan(&h.ID, &h.Name, &h.MAC, &entryID, &h.IP, &h.Note, &enabled, &created, &updated, &entryName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return h, ErrNotFound
		}
		return h, err
	}
	if entryID.Valid {
		h.EntryID = &entryID.Int64
	}
	h.Enabled = enabled == 1
	h.EntryName = entryName
	h.CreatedAt = fromUnix(created)
	h.UpdatedAt = fromUnix(updated)
	return h, nil
}

func (s *Store) CreateHost(h model.Host) (model.Host, error) {
	now := time.Now().UTC()
	res, err := s.db.Exec(`INSERT INTO hosts (name, mac, entry_id, ip, note, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, h.Name, h.MAC, nullInt64(h.EntryID), h.IP, h.Note, boolInt(h.Enabled), unix(now), unix(now))
	if err != nil {
		return h, err
	}
	h.ID, _ = res.LastInsertId()
	h.CreatedAt, h.UpdatedAt = now, now
	return h, nil
}

func (s *Store) UpdateHost(h model.Host) error {
	_, err := s.db.Exec(`UPDATE hosts SET name = ?, mac = ?, entry_id = ?, ip = ?, note = ?, enabled = ?,
		updated_at = ? WHERE id = ?`, h.Name, h.MAC, nullInt64(h.EntryID), h.IP, h.Note, boolInt(h.Enabled),
		unix(time.Now()), h.ID)
	return err
}

func (s *Store) GetHost(id int64) (model.Host, error) {
	return scanHost(s.db.QueryRow(`SELECT `+hostColumns+` FROM hosts h LEFT JOIN entries e ON e.id = h.entry_id WHERE h.id = ?`, id))
}

func (s *Store) HostByMAC(mac string) (model.Host, error) {
	return scanHost(s.db.QueryRow(`SELECT `+hostColumns+` FROM hosts h LEFT JOIN entries e ON e.id = h.entry_id WHERE h.mac = ?`, mac))
}

func (s *Store) ListHosts() ([]model.Host, error) {
	rows, err := s.db.Query(`SELECT ` + hostColumns + ` FROM hosts h LEFT JOIN entries e ON e.id = h.entry_id ORDER BY h.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Host, 0)
	for rows.Next() {
		h, err := scanHost(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *Store) DeleteHost(id int64) error {
	_, err := s.db.Exec(`DELETE FROM hosts WHERE id = ?`, id)
	return err
}

func (s *Store) CountHosts() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM hosts`).Scan(&n)
	return n, err
}

// Leases

func (s *Store) UpsertLease(l model.Lease) error {
	_, err := s.db.Exec(`INSERT INTO leases (mac, ip, hostname, expires_at, updated_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(mac) DO UPDATE SET ip = excluded.ip, hostname = excluded.hostname,
		expires_at = excluded.expires_at, updated_at = excluded.updated_at`,
		l.MAC, l.IP, l.Hostname, unix(l.ExpiresAt), unix(time.Now()))
	return err
}

func (s *Store) LeaseByMAC(mac string) (model.Lease, error) {
	return scanLease(s.db.QueryRow(`SELECT mac, ip, hostname, expires_at, updated_at FROM leases WHERE mac = ?`, mac))
}

func (s *Store) LeaseByIP(ip string) (model.Lease, error) {
	return scanLease(s.db.QueryRow(`SELECT mac, ip, hostname, expires_at, updated_at FROM leases WHERE ip = ?`, ip))
}

func scanLease(row interface{ Scan(...any) error }) (model.Lease, error) {
	var l model.Lease
	var expires, updated int64
	if err := row.Scan(&l.MAC, &l.IP, &l.Hostname, &expires, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return l, ErrNotFound
		}
		return l, err
	}
	l.ExpiresAt = fromUnix(expires)
	l.UpdatedAt = fromUnix(updated)
	return l, nil
}

func (s *Store) ListLeases() ([]model.Lease, error) {
	rows, err := s.db.Query(`SELECT mac, ip, hostname, expires_at, updated_at FROM leases ORDER BY ip`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Lease, 0)
	for rows.Next() {
		l, err := scanLease(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) DeleteLease(mac string) error {
	_, err := s.db.Exec(`DELETE FROM leases WHERE mac = ?`, mac)
	return err
}

func (s *Store) CleanupLeases() error {
	_, err := s.db.Exec(`DELETE FROM leases WHERE expires_at <= ?`, unix(time.Now()))
	return err
}

func (s *Store) CountLeases() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM leases WHERE expires_at > ?`, unix(time.Now())).Scan(&n)
	return n, err
}

// Events

func (s *Store) AddEvent(e model.Event) error {
	_, err := s.db.Exec(`INSERT INTO boot_events (mac, ip, arch, event, detail, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		e.MAC, e.IP, e.Arch, e.Event, e.Detail, unix(time.Now()))
	return err
}

func (s *Store) ListEvents(limit int) ([]model.Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT id, mac, ip, arch, event, detail, created_at FROM boot_events
		ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Event, 0)
	for rows.Next() {
		var e model.Event
		var created int64
		if err := rows.Scan(&e.ID, &e.MAC, &e.IP, &e.Arch, &e.Event, &e.Detail, &created); err != nil {
			return nil, err
		}
		e.CreatedAt = fromUnix(created)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) CountEvents() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM boot_events`).Scan(&n)
	return n, err
}

func (s *Store) PruneEvents(keep int) error {
	if keep < 1 {
		keep = 1000
	}
	_, err := s.db.Exec(`DELETE FROM boot_events WHERE id NOT IN (SELECT id FROM boot_events ORDER BY id DESC LIMIT ?)`, keep)
	return err
}

func nullInt64(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
