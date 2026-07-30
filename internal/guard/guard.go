// Package guard reports how full the filesystem behind a path is.
package guard

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
)

// Entry is one line of a mount table that we care about.
type Entry struct {
	Device     string
	MountPoint string
	FSType     string
}

// Usage is a single measurement taken on a mount point.
type Usage struct {
	Path       string
	MountPoint string
	Total      uint64
	Free       uint64
	Used       uint64
	Percent    float64
}

// ErrExceeded is the sentinel matched by ExceededError.
var ErrExceeded = errors.New("disk usage above threshold")

// ExceededError carries the numbers that tripped the threshold.
type ExceededError struct {
	MountPoint string
	Percent    float64
	Max        float64
}

func (e *ExceededError) Error() string {
	return fmt.Sprintf("%s at %.1f%%, limit %.1f%%", e.MountPoint, e.Percent, e.Max)
}

// Is lets callers use errors.Is(err, ErrExceeded).
func (e *ExceededError) Is(target error) bool { return target == ErrExceeded }

var mountEscapes = strings.NewReplacer(
	`\040`, " ",
	`\011`, "\t",
	`\012`, "\n",
	`\134`, `\`,
)

// ParseMounts reads a mount table in /proc/mounts format.
func ParseMounts(r io.Reader) ([]Entry, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var entries []Entry
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Fields(text)
		if len(fields) < 3 {
			return nil, fmt.Errorf("line %d: want at least 3 fields, got %d", line, len(fields))
		}
		entries = append(entries, Entry{
			Device:     mountEscapes.Replace(fields[0]),
			MountPoint: mountEscapes.Replace(fields[1]),
			FSType:     fields[2],
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

// ReadMounts parses the mount table stored at path, usually /proc/mounts.
func ReadMounts(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseMounts(f)
}

// ResolveMount returns the longest mount point that prefixes path.
func ResolveMount(path string, entries []Entry) (Entry, error) {
	cleaned := strings.TrimSuffix(path, "/")
	if cleaned == "" {
		cleaned = "/"
	}
	bestLen := -1
	var best Entry
	for _, e := range entries {
		mp := strings.TrimSuffix(e.MountPoint, "/")
		if mp == "" {
			mp = "/"
		}
		if mp != "/" && cleaned != mp && !strings.HasPrefix(cleaned, mp+"/") {
			continue
		}
		score := len(mp)
		if mp == "/" {
			score = 0
		}
		if score > bestLen {
			best, bestLen = e, score
		}
	}
	if bestLen < 0 {
		return Entry{}, fmt.Errorf("no mount entry matches %q", path)
	}
	return best, nil
}

// PercentUsed reports used space as a percentage of total.
func PercentUsed(total, free uint64) float64 {
	if total == 0 || free >= total {
		return 0
	}
	return float64(total-free) / float64(total) * 100
}

// Check compares a measurement against the configured maximum.
func Check(u Usage, max float64) error {
	if max <= 0 || max > 100 {
		return fmt.Errorf("max must be between 0 and 100, got %v", max)
	}
	if u.Percent > max {
		return &ExceededError{MountPoint: u.MountPoint, Percent: u.Percent, Max: max}
	}
	return nil
}

// Statfs measures the filesystem mounted at path.
func Statfs(path string) (total, free uint64, err error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	block := uint64(st.Bsize)
	return st.Blocks * block, st.Bavail * block, nil
}
