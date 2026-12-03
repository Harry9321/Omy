package metadata

import (
	"errors"
	"path/filepath"
	"testing"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestBucketLifecycle(t *testing.T) {
	s := newStore(t)
	if err := s.CreateBucket("b1", "alice"); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b1", "bob"); !errors.Is(err, ErrBucketExists) {
		t.Fatalf("want ErrBucketExists, got %v", err)
	}
	b, err := s.GetBucket("b1")
	if err != nil || b.OwnerID != "alice" || b.CreatedAt.IsZero() {
		t.Fatalf("got %+v, %v", b, err)
	}
	if _, err := s.GetBucket("nope"); !errors.Is(err, ErrNoSuchBucket) {
		t.Fatalf("want ErrNoSuchBucket, got %v", err)
	}
	_ = s.CreateBucket("a1", "alice")
	_ = s.CreateBucket("c1", "bob")
	l, _ := s.ListBuckets("alice")
	if len(l) != 2 || l[0].Name != "a1" || l[1].Name != "b1" {
		t.Fatalf("list scoped by owner and sorted: %+v", l)
	}
	if err := s.DeleteBucket("b1"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteBucket("b1"); !errors.Is(err, ErrNoSuchBucket) {
		t.Fatalf("want ErrNoSuchBucket, got %v", err)
	}
}

func TestDeleteNonEmptyBucket(t *testing.T) {
	s := newStore(t)
	_ = s.CreateBucket("b", "o")
	if _, err := s.db.Exec(`INSERT INTO objects(bucket,key,owner_id,size,etag,created_at) VALUES('b','k','o',0,'x','t')`); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteBucket("b"); !errors.Is(err, ErrBucketNotEmpty) {
		t.Fatalf("want ErrBucketNotEmpty, got %v", err)
	}
}
