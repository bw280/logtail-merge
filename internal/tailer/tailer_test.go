package tailer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const nl = string(byte(10))

func TestParseTimestamp(t *testing.T) {
	line := "2024-03-01T10:00:00Z cron[42]: run"
	ts, ok := ParseTimestamp(line)
	if !ok {
		t.Fatal("expected timestamp")
	}
	if ts.UTC().Format(time.RFC3339) != "2024-03-01T10:00:00Z" {
		t.Fatalf("unexpected timestamp: %s", ts)
	}
}

func TestParseTimestampRejectsPlainText(t *testing.T) {
	if _, ok := ParseTimestamp("cron started"); ok {
		t.Fatal("plain text should not parse")
	}
}

func TestReadOnceMergesByTimestamp(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a.log")
	second := filepath.Join(dir, "b.log")
	writeFile(t, first, "2024-03-01T10:00:02Z a2"+nl+"2024-03-01T10:00:04Z a4"+nl)
	writeFile(t, second, "2024-03-01T10:00:01Z b1"+nl+"2024-03-01T10:00:03Z b3"+nl)

	entries, err := New([]string{first, second}, Options{}).ReadOnce()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Fatalf("got %d entries", len(entries))
	}
	want := []string{"b1", "a2", "b3", "a4"}
	for i, suffix := range want {
		if !strings.HasSuffix(entries[i].Line, suffix) {
			t.Fatalf("entry %d = %q", i, entries[i].Line)
		}
	}
}

func TestReadOnceAdvancesOffsets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cron.log")
	writeFile(t, path, "2024-03-01T10:00:01Z first"+nl)
	tail := New([]string{path}, Options{Follow: true, Poll: time.Millisecond})

	entries, err := tail.ReadOnce()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("first read got %d entries", len(entries))
	}

	appendFile(t, path, "2024-03-01T10:00:02Z second"+nl)
	entries, err = tail.ReadOnce()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !strings.HasSuffix(entries[0].Line, "second") {
		t.Fatalf("second read = %#v", entries)
	}
}

func TestReadOnceKeepsPartialLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cron.log")
	writeFile(t, path, "2024-03-01T10:00:01Z par")
	tail := New([]string{path}, Options{Follow: true, Poll: time.Millisecond})
	if entries, err := tail.ReadOnce(); err != nil || len(entries) != 0 {
		t.Fatalf("partial read = %d, %v", len(entries), err)
	}

	appendFile(t, path, "tial"+nl)
	entries, err := tail.ReadOnce()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !strings.HasSuffix(entries[0].Line, "partial") {
		t.Fatalf("completed read = %#v", entries)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendFile(t *testing.T, path, body string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(body); err != nil {
		t.Fatal(err)
	}
}
