// Package metadata stores buckets and object records in SQLite (ADR 0003, 0018).
package metadata

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite" // registers the "sqlite" driver
	sqlite3 "modernc.org/sqlite/lib"
)

var (
	ErrBucketExists   = errors.New("bucket already exists")
	ErrNoSuchBucket   = errors.New("no such bucket")
	ErrBucketNotEmpty = errors.New("bucket not empty")
)

// Store is the SQLite-backed metadata store. The API layer will depend on an interface it defines
// itself (ADR 0003 update); Store just has to satisfy it.
type Store struct{ db *sql.DB }

type Bucket struct {
	Name      string
	OwnerID   string
	CreatedAt time.Time
}

// objects.payload holds small objects (ADR 0013); blob_id names a file for large ones (ADR 0004).
const schema = `
CREATE TABLE IF NOT EXISTS buckets(
  name TEXT PRIMARY KEY, owner_id TEXT NOT NULL, created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS objects(
  bucket TEXT NOT NULL REFERENCES buckets(name), key TEXT NOT NULL,
  owner_id TEXT NOT NULL, size INTEGER NOT NULL, etag TEXT NOT NULL,
  content_type TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL,
  payload BLOB, blob_id TEXT,
  PRIMARY KEY (bucket, key));`

// Open opens (creating if needed) the database at path. Use ":memory:" for tests.
func Open(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // one writer; avoids "database is locked"
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}
	return &Store{db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) CreateBucket(name, ownerID string) error {
	_, err := s.db.Exec(`INSERT INTO buckets(name, owner_id, created_at) VALUES(?,?,?)`,
		name, ownerID, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil && isUnique(err) {
		return ErrBucketExists
	}
	return err
}

func (s *Store) GetBucket(name string) (Bucket, error) {
	var b Bucket
	var ts string
	err := s.db.QueryRow(`SELECT name, owner_id, created_at FROM buckets WHERE name=?`, name).
		Scan(&b.Name, &b.OwnerID, &ts)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrNoSuchBucket
	}
	if err != nil {
		return b, err
	}
	b.CreatedAt, err = time.Parse(time.RFC3339Nano, ts)
	return b, err
}

// ListBuckets returns the owner's buckets ordered by name.
func (s *Store) ListBuckets(ownerID string) ([]Bucket, error) {
	rows, err := s.db.Query(`SELECT name, owner_id, created_at FROM buckets WHERE owner_id=? ORDER BY name`, ownerID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Bucket
	for rows.Next() {
		var b Bucket
		var ts string
		if err := rows.Scan(&b.Name, &b.OwnerID, &ts); err != nil {
			return nil, err
		}
		if b.CreatedAt, err = time.Parse(time.RFC3339Nano, ts); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBucket removes an empty bucket.
func (s *Store) DeleteBucket(name string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // no-op after Commit
	var exists, objects int
	if err := tx.QueryRow(`SELECT count(*) FROM buckets WHERE name=?`, name).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return ErrNoSuchBucket
	}
	if err := tx.QueryRow(`SELECT count(*) FROM objects WHERE bucket=?`, name).Scan(&objects); err != nil {
		return err
	}
	if objects > 0 {
		return ErrBucketNotEmpty
	}
	if _, err := tx.Exec(`DELETE FROM buckets WHERE name=?`, name); err != nil {
		return err
	}
	return tx.Commit()
}

// isUnique reports a PRIMARY KEY or UNIQUE violation using the driver's typed error code.
func isUnique(err error) bool {
	var e *sqlite.Error
	if !errors.As(err, &e) {
		return false
	}
	return e.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY || e.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
