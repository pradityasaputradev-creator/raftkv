package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")

	s := open(t, path)
	s.Put("a", "1")
	s.Put("b", "2")
	s.Delete("b")
	s.Close()

	// simulasi record kepotong gara-gara crash
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte{1, 2, 3})
	f.Close()

	s = open(t, path)
	defer s.Close()

	if v, ok := s.Get("a"); !ok || v != "1" {
		t.Fatalf("a = %q, %v", v, ok)
	}
	if _, ok := s.Get("b"); ok {
		t.Fatal("b harusnya sudah terhapus")
	}
}
func TestTornTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")

	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Put("a", "1")
	s.Put("b", "2")
	s.Close()

	// potong 3 byte terakhir, record "b" jadi rusak
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, info.Size()-3); err != nil {
		t.Fatal(err)
	}

	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if _, ok := s.Get("a"); !ok {
		t.Fatal("a harusnya masih ada")
	}
	if _, ok := s.Get("b"); ok {
		t.Fatal("b harusnya dibuang")
	}
}
