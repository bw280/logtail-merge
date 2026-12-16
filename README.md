# logtail-merge

Merge timestamp-prefixed lines from several cron log files into one ordered stream.

```console
$ go run . /var/log/cron /var/log/cron.1 --since 2024-03-01T09:00:00Z
2024-03-01T09:00:01Z cron[412]: job audit started
2024-03-01T09:00:02Z cron[413]: run-parts /etc/cron.hourly
```

The command accepts one or more paths. It reads complete lines, parses the leading RFC3339 timestamp, and prints lines in timestamp order.

## Quick start

```console
$ go install github.com/bw280/logtail-merge@latest
$ logtail /var/log/cron /var/log/cron.1
```

Follow mode polls each file and emits newly appended lines:

```console
$ logtail /var/log/cron /var/log/cron.1 --follow --poll 500ms
```

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| --follow | false | Keep polling files for appended lines |
| --poll | 250ms | Poll interval used by follow mode |
| --since | empty | Drop lines before an RFC3339 timestamp |

Exit codes:

| Code | Meaning |
| --- | --- |
| 0 | Stream completed, or follow mode stopped by signal |
| 1 | A file could not be read |
| 2 | Invalid flags, missing paths, or bad --since value |

## Input contract

A line is eligible when it begins with a parseable timestamp:

```text
2024-03-01T10:00:00Z cron[42]: session opened
2024-03-01 10:00:01 cron[42]: session closed
```

Lines without a timestamp are skipped. Partial lines at EOF are retained and completed on the next poll.

## Merge behaviour

Non-follow mode reads each file from the beginning, sorts all entries by timestamp, and prints the result. Ties keep the order in which lines were read.

Follow mode reads from stored offsets and emits each poll batch in timestamp order. A late append can therefore appear after a newer line from an earlier batch. This is a deliberate trade-off for simple polling without file watchers.

## Development

```console
$ go test ./...
$ go vet ./...
$ gofmt -l .
```

The implementation uses only the Go standard library. The reader keeps an offset and a partial-line buffer per path.

## Limits and license

The tailer expects regular files. It does not rotate paths, compress archives, or parse multiline records. Log rotation that replaces a file is visible only through the new file contents at the next poll.

Released under the MIT license.
