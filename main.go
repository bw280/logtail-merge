package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bw280/logtail-merge/internal/tailer"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("logtail", flag.ContinueOnError)
	fs.SetOutput(stderr)
	follow := fs.Bool("follow", false, "keep reading appended lines")
	poll := fs.Duration("poll", 250*time.Millisecond, "follow poll interval")
	sinceRaw := fs.String("since", "", "only lines at or after RFC3339 timestamp")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: logtail [flags] file [file...]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	paths := fs.Args()
	if len(paths) == 0 {
		fs.Usage()
		return 2
	}
	if *poll <= 0 {
		fmt.Fprintln(stderr, "poll interval must be positive")
		return 2
	}
	opts := tailer.Options{Follow: *follow, Poll: *poll}
	if *sinceRaw != "" {
		ts, err := time.Parse(time.RFC3339, *sinceRaw)
		if err != nil {
			fmt.Fprintln(stderr, "invalid since:", err)
			return 2
		}
		opts.Since = ts
	}
	tail := tailer.New(paths, opts)
	if !opts.Follow {
		entries, err := tail.ReadOnce()
		if err != nil {
			fmt.Fprintln(stderr, "read:", err)
			return 1
		}
		for _, entry := range entries {
			fmt.Fprintln(stdout, entry.Line)
		}
		return 0
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := tail.Run(ctx, stdout); err != nil && err != context.Canceled {
		fmt.Fprintln(stderr, "tail:", err)
		return 1
	}
	return 0
}
