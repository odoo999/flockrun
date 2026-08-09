package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const usageText = `usage: flockrun <lock-path> [flags] -- <command> [args...]

Acquires an exclusive advisory lock on <lock-path>, then runs the command
while the lock is held. Flags go after the lock path and before --.

Flags:
  -wait duration    how long to queue for the lock (default 10s, 0 = fail fast)
  -poll duration    retry interval while waiting (default 100ms)
  -journal path     append one JSON line per run to this file
  -payload path     hash a JSON payload file and record the digest
  -quiet            suppress the startup line on stderr
`

// options holds everything parsed from the command line.
type options struct {
	lockPath string
	command  []string
	wait     time.Duration
	poll     time.Duration
	journal  string
	payload  string
	quiet    bool
}

// parseArgs splits the lock path, flags, and the command after --.
func parseArgs(argv []string) (options, error) {
	var opts options
	if len(argv) == 0 {
		return opts, errors.New("missing lock path")
	}
	split := -1
	for i, arg := range argv {
		if arg == "--" {
			split = i
			break
		}
	}
	if split < 0 {
		return opts, errors.New("missing -- before command")
	}
	head := argv[:split]
	command := argv[split+1:]
	if len(command) == 0 {
		return opts, errors.New("missing command after --")
	}
	opts.lockPath = head[0]
	opts.command = command

	fs := flag.NewFlagSet("flockrun", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	wait := fs.Duration("wait", 10*time.Second, "lock wait budget")
	poll := fs.Duration("poll", 100*time.Millisecond, "lock retry interval")
	journal := fs.String("journal", "", "JSON lines journal path")
	payload := fs.String("payload", "", "JSON payload file to hash")
	quiet := fs.Bool("quiet", false, "suppress startup line")
	if err := fs.Parse(head[1:]); err != nil {
		return opts, err
	}
	if fs.NArg() != 0 {
		return opts, fmt.Errorf("unexpected argument %q before --", fs.Arg(0))
	}
	opts.wait = *wait
	opts.poll = *poll
	opts.journal = *journal
	opts.payload = *payload
	opts.quiet = *quiet
	return opts, nil
}

// runCommand executes the child process with inherited streams.
func runCommand(command []string) (int, error) {
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	return 1, err
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "flockrun: %v\n\n%s", err, usageText)
		os.Exit(2)
	}
	digest := ""
	if opts.payload != "" {
		digest, err = payloadDigest(opts.payload)
		if err != nil {
			fmt.Fprintf(os.Stderr, "flockrun: %v\n", err)
			os.Exit(2)
		}
	}
	lock, err := acquire(opts.lockPath, opts.wait, opts.poll)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flockrun: %v\n", err)
		os.Exit(3)
	}
	if !opts.quiet {
		fmt.Fprintf(os.Stderr, "flockrun: holding %s\n", opts.lockPath)
	}
	started := time.Now()
	code, runErr := runCommand(opts.command)
	entry := newEntry(opts.lockPath, opts.command, code, time.Since(started))
	entry.PayloadDigest = digest
	releaseErr := lock.Release()
	if opts.journal != "" {
		if err := appendEntry(opts.journal, entry); err != nil {
			fmt.Fprintf(os.Stderr, "flockrun: journal: %v\n", err)
			if runErr == nil {
				runErr = err
			}
		}
	}
	if runErr != nil {
		fmt.Fprintf(os.Stderr, "flockrun: %v\n", runErr)
		os.Exit(1)
	}
	if releaseErr != nil {
		fmt.Fprintf(os.Stderr, "flockrun: release: %v\n", releaseErr)
		os.Exit(1)
	}
	os.Exit(code)
}
