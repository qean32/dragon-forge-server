package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMarkdownStore(t *testing.T) {
	dir := t.TempDir()
	if _, err := NewMarkdownStore(filepath.Join(dir, "inside"), dir); err == nil {
		t.Fatal("public directory allowed")
	}
	store, err := NewMarkdownStore(filepath.Join(dir, "private"), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Read("../notes.md"); !errors.Is(err, ErrMarkdownRead) {
		t.Fatal(err)
	}
	if err = store.Remove("../notes.md"); err == nil {
		t.Fatal("bad key")
	}
	if _, err = store.Write(1, 1, string([]byte{0xff})); !errors.Is(err, ErrMarkdownInvalid) {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "private", "scenario-1"), []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Write(1, 1, ""); !errors.Is(err, ErrMarkdownWrite) {
		t.Fatal(err)
	}
}
