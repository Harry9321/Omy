package storage

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestWriteOpenDelete(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Write(strings.NewReader("hello"))
	if err != nil || b.Size != 5 || b.MD5 != "5d41402abc4b2a76b9719d911017c592" {
		t.Fatalf("got %+v, %v", b, err)
	}
	f, err := s.Open(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(f)
	_ = f.Close()
	if string(data) != "hello" {
		t.Fatalf("read %q", data)
	}
	if err := s.Delete(b.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(b.ID); err != nil {
		t.Fatalf("second delete should be a no-op: %v", err)
	}
	if _, err := s.Open(b.ID); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("want not-exist, got %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestFailedWriteLeavesNoTempFile(t *testing.T) {
	dir := t.TempDir()
	s, _ := New(dir)
	if _, err := s.Write(failingReader{}); err == nil {
		t.Fatal("expected error")
	}
	if left, _ := os.ReadDir(dir + "/tmp"); len(left) != 0 {
		t.Fatalf("temp files left behind: %d", len(left))
	}
}
