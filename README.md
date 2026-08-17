# batchrun-cli

`batchrun-cli` runs a shell command once for every JSON object in a JSONL file. It keeps a fixed number of jobs in flight, gives each command the raw JSON line on stdin, and prints a compact pass/fail summary.

## Quick start

```sh
go run . jobs.jsonl --concurrency 4 -- ./job.sh
```

`jobs.jsonl`:

```json
{"id":"archive-2024-01","path":"/var/log/2024-01.log.gz"}
{"id":"archive-2024-02","path":"/var/log/2024-02.log.gz"}
```

`./job.sh` can read stdin and the job id:

```sh
#!/bin/sh
set -eu
payload=$(cat)
printf 'processing %s: %s\n' "$BATCHRUN_JOB_ID" "$payload"
```

Sample output:

```text
ok archive-2024-01 41ms
ok archive-2024-02 38ms
```

## How it works

- `ReadJobs` scans the JSONL file with a `bufio.Scanner` and a 4 MiB line ceiling.
- Blank lines are skipped; every other line must be a JSON object.
- An object without an `id` gets a generated `line-N` id.
- Each command receives the original JSON line on stdin.
- `BATCHRUN_JOB_ID` and `BATCHRUN_JOB_LINE` are added to the environment.
- At most `--concurrency` commands run at once.
- Results are printed in input order after the batch drains.
- A non-zero command exit marks the job as failed and makes the runner exit 1.

## Options

```text
batchrun <jobs.jsonl> --concurrency <n> -- <command> [args...]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `--concurrency` | `1` | Maximum number of commands in flight. |
| `-c` | `1` | Short form of `--concurrency`. |

The command is required and starts after `--`. Unknown flags are rejected before any job is read.

## Output and exit codes

Successful jobs print `ok <id> <duration>` on stdout. Failed jobs print `fail <id> <error>` and any captured stderr on stderr. Exit code `0` means every job passed, `1` means at least one job failed, and `2` means the arguments or input file were invalid.

## Development

```sh
git clone https://github.com/olnkovich/batchrun-cli
cd batchrun-cli
go test ./...
```

The implementation uses only the Go standard library. Tests cover argument parsing, scanner limits, JSONL validation, and command execution.
