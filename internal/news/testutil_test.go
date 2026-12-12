package news

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func tempStore(t *testing.T, now func() time.Time) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := NewStore(filepath.Join(dir, "news.json"), now, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
