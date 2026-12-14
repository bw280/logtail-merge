package tailer

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const newline = byte(10)

var timestampLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
}

type Options struct {
	Follow bool
	Poll   time.Duration
	Since  time.Time
}

type Entry struct {
	Time   time.Time
	Source string
	Line   string
	Seq    int
}

func ParseTimestamp(line string) (time.Time, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return time.Time{}, false
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return time.Time{}, false
	}
	token := fields[0]
	for _, layout := range timestampLayouts {
		if ts, err := time.Parse(layout, token); err == nil {
			return ts, true
		}
	}
	return time.Time{}, false
}

type Tailer struct {
	paths    []string
	opts     Options
	offsets  map[string]int64
	partials map[string]string
	seq      int
}

func New(paths []string, opts Options) *Tailer {
	if opts.Poll <= 0 {
		opts.Poll = 250 * time.Millisecond
	}
	return &Tailer{
		paths:    paths,
		opts:     opts,
		offsets:  make(map[string]int64),
		partials: make(map[string]string),
	}
}

func (t *Tailer) ReadOnce() ([]Entry, error) {
	entries := make([]Entry, 0, len(t.paths))
	for _, path := range t.paths {
		fileEntries, err := t.readFile(path)
		if err != nil {
			return nil, err
		}
		entries = append(entries, fileEntries...)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Time.Equal(entries[j].Time) {
			return entries[i].Seq < entries[j].Seq
		}
		return entries[i].Time.Before(entries[j].Time)
	})
	return entries, nil
}

func (t *Tailer) readFile(path string) ([]Entry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if _, err := file.Seek(t.offsets[path], io.SeekStart); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(file)
	partial := t.partials[path]
	entries := make([]Entry, 0, 8)
	for {
		chunk, readErr := reader.ReadString(newline)
		partial += chunk
		if strings.HasSuffix(partial, string(newline)) {
			line := strings.TrimSuffix(partial, string(newline))
			line = strings.TrimSuffix(line, string(byte(13)))
			partial = ""
			if line != "" {
				if entry, ok := t.entry(path, line); ok {
					entries = append(entries, entry)
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
	}
	t.partials[path] = partial
	position, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return nil, err
	}
	t.offsets[path] = position
	return entries, nil
}

func (t *Tailer) entry(path, line string) (Entry, bool) {
	ts, ok := ParseTimestamp(line)
	if !ok {
		return Entry{}, false
	}
	if !t.opts.Since.IsZero() && ts.Before(t.opts.Since) {
		return Entry{}, false
	}
	t.seq++
	return Entry{
		Time:   ts,
		Source: filepath.Base(path),
		Line:   line,
		Seq:    t.seq,
	}, true
}

func (t *Tailer) Run(ctx context.Context, out io.Writer) error {
	ticker := time.NewTicker(t.opts.Poll)
	defer ticker.Stop()
	for {
		entries, err := t.ReadOnce()
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if _, err := fmt.Fprintln(out, entry.Line); err != nil {
				return err
			}
		}
		if !t.opts.Follow {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
