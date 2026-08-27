# diskguard-cli

diskguard looks at a path, finds the mount that owns it, and exits non-zero when that mount is fuller than the threshold you pass. Small enough to sit in a git pre-receive hook or a cron job.

## Quick start

```console
$ go build -o diskguard .
$ ./diskguard /var --max 85
/ /var 61.3% (max 85.0%) ok
$ echo $?
0
```

When the mount is over the line:

```console
$ ./diskguard /srv/artifacts --max 70
/srv /srv/artifacts 88.4% (max 70.0%) over
$ echo $?
1
```

## Install

```console
$ git clone https://github.com/alera111-1940/diskguard-cli
$ cd diskguard-cli
$ go install .
```

## Options

| flag | default | meaning |
| --- | --- | --- |
| `-max` | `85` | usage percent that counts as full |
| `-json` | `false` | print a JSON report instead of a line |

Exit codes: `0` under the threshold, `1` over it, `2` for bad flags or an unreadable path.

## Hook example

A pre-receive hook that refuses pushes onto a full disk:

```sh
#!/bin/sh
set -eu
diskguard /srv/git --max 90 || {
	echo "push rejected: disk is too full" >&2
	exit 1
}
```

## How it works

- reads `/proc/mounts` and keeps the longest mount point that prefixes the target path
- calls `statfs` on that mount and counts blocks available to unprivileged users, so root-reserved space is not treated as free
- compares the result against `-max` and sets the exit code

## Tests

```console
$ go test ./...
```

Table tests cover mount parsing, prefix resolution, the percentage maths, and the CLI exit codes.

## Limits

Linux only, since it leans on `/proc/mounts` and `syscall.Statfs`. Paths are made absolute but not symlink-resolved.
