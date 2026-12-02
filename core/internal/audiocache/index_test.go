package audiocache

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func reopen(t *testing.T, dir string) *Cache {
	t.Helper()
	c, err := New(dir, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// A record whose file is as the index saw it is taken from the index, not
// read: rewriting it behind the index's back, at the same size and time,
// goes unnoticed.
func TestStartReadsRecordsFromTheIndex(t *testing.T) {
	dir := t.TempDir()
	c := reopen(t, dir)
	fill(t, c, "track00001", bytes.Repeat([]byte("a"), 300), 600)
	reopen(t, dir) // writes the index

	path := filepath.Join(dir, "track00001.json")
	info, _ := os.Stat(path)
	raw, _ := os.ReadFile(path)
	forged := bytes.Replace(raw, []byte(`"size":600`), []byte(`"size":900`), 1)
	if bytes.Equal(raw, forged) {
		t.Fatalf("record not as expected: %s", raw)
	}
	_ = os.WriteFile(path, forged, 0o600)
	_ = os.Chtimes(path, info.ModTime(), info.ModTime())

	if m, _ := reopen(t, dir).Get("track00001"); m.Size != 600 {
		t.Fatalf("size %d: the record was read, not the index", m.Size)
	}
}

// A record that changed since the index was written is read again.
func TestChangedRecordIsReadAgain(t *testing.T) {
	dir := t.TempDir()
	c := reopen(t, dir)
	whole := bytes.Repeat([]byte("ab"), 300)
	fill(t, c, "track00001", whole[:200], int64(len(whole)))
	c = reopen(t, dir)

	path := filepath.Join(dir, "track00001.json")
	before, _ := os.Stat(path)
	fill(t, c, "track00001", whole[200:], 0)
	// Some filesystems keep coarse times; make the rewrite tell.
	_ = os.Chtimes(path, before.ModTime().Add(time.Second), before.ModTime().Add(time.Second))

	if m, _ := reopen(t, dir).Get("track00001"); !m.Complete() {
		t.Fatalf("stale record from the index: %+v", m)
	}
}

// The folder wins over the index: a track whose audio is gone is dropped,
// and one with no copy in the index is read.
func TestIndexDoesNotOutliveTheFiles(t *testing.T) {
	dir := t.TempDir()
	c := reopen(t, dir)
	fill(t, c, "track00001", []byte("one"), 3)
	fill(t, c, "track00002", []byte("two"), 3)
	c = reopen(t, dir)
	fill(t, c, "track00003", []byte("three"), 5)
	_ = os.Remove(filepath.Join(dir, "track00001.audio"))

	c = reopen(t, dir)
	if _, ok := c.Get("track00001"); ok {
		t.Error("a track with no audio survived")
	}
	if _, err := os.Stat(filepath.Join(dir, "track00001.json")); err == nil {
		t.Error("its record was left behind")
	}
	for _, id := range []string{"track00002", "track00003"} {
		if _, ok := c.Get(id); !ok {
			t.Errorf("%s lost", id)
		}
	}
	if bytes, tracks := c.Usage(); bytes != 8 || tracks != 2 {
		t.Errorf("usage %d bytes in %d tracks", bytes, tracks)
	}
}

// An index that cannot be read is no worse than none.
func TestBrokenIndexIsIgnored(t *testing.T) {
	dir := t.TempDir()
	c := reopen(t, dir)
	fill(t, c, "track00001", []byte("one"), 3)
	for _, junk := range []string{"{", `{"version":99,"tracks":{}}`} {
		_ = os.WriteFile(filepath.Join(dir, indexFile), []byte(junk), 0o600)
		if _, ok := reopen(t, dir).Get("track00001"); !ok {
			t.Fatalf("index %q lost the track", junk)
		}
	}
}

// The index's own files are not taken for tracks.
func TestIndexIsNotATrack(t *testing.T) {
	dir := t.TempDir()
	c := reopen(t, dir)
	fill(t, c, "track00001", []byte("one"), 3)
	reopen(t, dir)
	if _, tracks := reopen(t, dir).Usage(); tracks != 1 {
		t.Fatalf("%d tracks", tracks)
	}
	if _, err := os.Stat(filepath.Join(dir, indexFile)); err != nil {
		t.Fatalf("no index written: %v", err)
	}
}
