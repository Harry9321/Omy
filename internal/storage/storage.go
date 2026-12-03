// Package storage keeps large object bytes as files (ADR 0004, 0005).
package storage

import (
	"crypto/md5" //nolint:gosec // MD5 is the S3 ETag, not a security control
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type Store struct{ root string }

// Blob describes a written file.
type Blob struct {
	ID   string
	Size int64
	MD5  string // hex, the S3 ETag
}

// New prepares root/tmp and root/blobs. Temp files live beside blobs so rename stays on one filesystem.
func New(root string) (*Store, error) {
	for _, d := range []string{"tmp", "blobs"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			return nil, err
		}
	}
	return &Store{root}, nil
}

func (s *Store) path(id string) (string, error) {
	if len(id) < 4 {
		return "", fmt.Errorf("invalid blob id %q", id)
	}
	return filepath.Join(s.root, "blobs", id[:2], id[2:4], id), nil
}

// Write streams r to a temp file, fsyncs it, then renames it into its sharded path.
// A crash leaves at most a temp file or an unreferenced blob (cleaned up in Phase 4), never a half-written blob.
func (s *Store) Write(r io.Reader) (b Blob, err error) {
	f, err := os.CreateTemp(filepath.Join(s.root, "tmp"), "put-*")
	if err != nil {
		return b, err
	}
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(f.Name())
		}
	}()
	h := md5.New() //nolint:gosec
	if b.Size, err = io.Copy(io.MultiWriter(f, h), r); err != nil {
		return b, err
	}
	if err = f.Sync(); err != nil {
		return b, err
	}
	if err = f.Close(); err != nil {
		return b, err
	}
	var raw [16]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return b, err
	}
	b.ID, b.MD5 = hex.EncodeToString(raw[:]), hex.EncodeToString(h.Sum(nil))
	final, err := s.path(b.ID)
	if err != nil {
		return b, err
	}
	dir := filepath.Dir(final)
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return b, err
	}
	if err = os.Rename(f.Name(), final); err != nil {
		return b, err
	}
	return b, syncDir(dir)
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	if err := d.Sync(); err != nil {
		_ = d.Close()
		return err
	}
	return d.Close()
}

func (s *Store) Open(id string) (*os.File, error) {
	p, err := s.path(id)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

// Delete removes a blob; a missing file is not an error.
func (s *Store) Delete(id string) error {
	p, err := s.path(id)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
