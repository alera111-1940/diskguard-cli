// Package guard reports how full the filesystem behind a path is.
package guard

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Entry is one line of a mount table that we care about.
type Entry struct {
	Device     string
	MountPoint string
	FSType     string
}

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
