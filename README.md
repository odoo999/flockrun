# flockrun

Takes an advisory lock on a path, then runs a command while the lock is held.

```
flockrun /tmp/job.lock -- ./job.sh
```

Build with `go build ./...` and test with `go test ./...`.
