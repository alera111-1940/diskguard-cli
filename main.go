// Command diskguard fails when the filesystem behind a path is too full.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/alera111-1940/diskguard-cli/internal/guard"
)

const (
	exitOK       = 0
	exitExceeded = 1
	exitUsage    = 2
)

type config struct {
	path   string
	max    float64
	asJSON bool
}

type report struct {
	Path    string  `json:"path"`
	Mount   string  `json:"mount"`
	Percent float64 `json:"percent"`
	Max     float64 `json:"max"`
	OK      bool    `json:"ok"`
}

type probeFunc func(path string) (guard.Usage, error)

func parseArgs(args []string, stderr io.Writer) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("diskguard", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Float64Var(&cfg.max, "max", 85, "usage percent that counts as full")
	fs.BoolVar(&cfg.asJSON, "json", false, "print a JSON report")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: diskguard [flags] <path>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return cfg, fmt.Errorf("want one path, got %d arguments", fs.NArg())
	}
	cfg.path = fs.Arg(0)
	if cfg.max <= 0 || cfg.max > 100 {
		return cfg, fmt.Errorf("max must sit between 0 and 100, got %v", cfg.max)
	}
	return cfg, nil
}

func systemProbe(path string) (guard.Usage, error) {
	mounts, err := guard.ReadMounts("/proc/mounts")
	if err != nil {
		return guard.Usage{}, err
	}
	entry, err := guard.ResolveMount(path, mounts)
	if err != nil {
		return guard.Usage{}, err
	}
	total, free, err := guard.Statfs(entry.MountPoint)
	if err != nil {
		return guard.Usage{}, err
	}
	return guard.Usage{
		Path:       path,
		MountPoint: entry.MountPoint,
		Total:      total,
		Free:       free,
		Used:       total - free,
		Percent:    guard.PercentUsed(total, free),
	}, nil
}

func run(args []string, stdout, stderr io.Writer, probe probeFunc) int {
	cfg, err := parseArgs(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return exitUsage
	}
	abs, err := filepath.Abs(cfg.path)
	if err != nil {
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return exitUsage
	}
	usage, err := probe(abs)
	if err != nil {
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return exitUsage
	}
	code := exitOK
	if err := guard.Check(usage, cfg.max); err != nil {
		if !errors.Is(err, guard.ErrExceeded) {
			fmt.Fprintf(stderr, "diskguard: %v\n", err)
			return exitUsage
		}
		code = exitExceeded
	}
	if cfg.asJSON {
		out := report{Path: usage.Path, Mount: usage.MountPoint, Percent: usage.Percent, Max: cfg.max, OK: code == exitOK}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			return exitUsage
		}
		return code
	}
	state := "ok"
	if code == exitExceeded {
		state = "over"
	}
	fmt.Fprintf(stdout, "%s %s %.1f%% (max %.1f%%) %s\n", usage.MountPoint, usage.Path, usage.Percent, cfg.max, state)
	return code
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, systemProbe))
}
