# flockrun

Cron entries and deploy hooks overlap more often than they should: two copies of the same job start, both write the same state, and the payload ends up half-delivered. flockrun takes one exclusive advisory lock on a path and only then runs the command you pass it. The lock is dropped when the child exits.

## Behaviour

- Backed by a real `flock(2)` on the lock file, so it works across processes and shells.
- The lock file is created with mode 0644 when missing; parent directories are created too.
- `-wait` bounds how long the runner queues for the lock; `0` fails fast.
- `-poll` sets the retry interval used while waiting.
- `-journal` appends one JSON object per run: command, exit code, duration, status.
- `-payload` verifies a file is valid JSON and records its SHA-256 digest in the journal.
- Exit codes: `2` usage or payload error, `3` lock timeout, otherwise the child's status.

## Usage

```
flockrun /tmp/job.lock -- ./job.sh
flockrun /tmp/job.lock -wait 30s -journal runs.jsonl -- ./deploy.sh --dry-run
flockrun /tmp/hook.lock -payload payload.json -quiet -- ./deliver.sh
```

A journal line looks like this:

```
{"time":"2024-05-02T09:14:03Z","lock":"/tmp/hook.lock","command":["./deliver.sh"],"exit_code":0,"duration_ms":412,"status":"ok"}
```

## Caveats

- Advisory only: a process that never opens the lock file is not blocked.
- Lock files are not deleted; the next run reuses the same inode.
- The journal is append-only JSON lines, so rotation is the caller's job.

## Tests

```
go test ./...
```
