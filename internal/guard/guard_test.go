package guard

import (
	"errors"
	"strings"
	"testing"
)

func TestParseMounts(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    int
		wantErr bool
		mount   string
	}{
		{name: "plain table", input: "/dev/sda1 / ext4 rw 0 0\nproc /proc proc rw 0 0", want: 2, mount: "/"},
		{name: "comments and blanks", input: "# device mount fstype\n\n/dev/sda1 / ext4 rw 0 0", want: 1, mount: "/"},
		{name: "escaped space", input: `/dev/sdb1 /mnt/tmp\040dir ext4 rw 0 0`, want: 1, mount: "/mnt/tmp dir"},
		{name: "short line", input: "/dev/sda1 /", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entries, err := ParseMounts(strings.NewReader(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatal("want error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(entries) != tc.want {
				t.Fatalf("entries = %d, want %d", len(entries), tc.want)
			}
			if entries[0].MountPoint != tc.mount {
				t.Fatalf("mount = %q, want %q", entries[0].MountPoint, tc.mount)
			}
		})
	}
}

func TestResolveMount(t *testing.T) {
	entries := []Entry{
		{Device: "root", MountPoint: "/"},
		{Device: "srv", MountPoint: "/srv"},
		{Device: "srvgit", MountPoint: "/srv/git"},
	}
	cases := []struct{ name, path, want string }{
		{"root path", "/", "/"},
		{"nested mount", "/srv/git/repo.git", "/srv/git"},
		{"sibling mount", "/srv/www", "/srv"},
		{"unrelated path", "/home/me", "/"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := ResolveMount(tc.path, entries)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if entry.MountPoint != tc.want {
				t.Fatalf("mount = %q, want %q", entry.MountPoint, tc.want)
			}
		})
	}
	if _, err := ResolveMount("/srv", nil); err == nil {
		t.Fatal("want error for an empty table")
	}
}

func TestPercentUsed(t *testing.T) {
	cases := []struct {
		name        string
		total, free uint64
		want        float64
	}{
		{"empty disk", 0, 0, 0},
		{"half full", 100, 50, 50},
		{"free above total", 100, 120, 0},
	}
	for _, tc := range cases {
		if got := PercentUsed(tc.total, tc.free); got != tc.want {
			t.Fatalf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestCheck(t *testing.T) {
	usage := Usage{MountPoint: "/srv", Percent: 88.4}
	if err := Check(usage, 85); !errors.Is(err, ErrExceeded) {
		t.Fatalf("want ErrExceeded, got %v", err)
	}
	if err := Check(usage, 90); err != nil {
		t.Fatalf("want nil, got %v", err)
	}
	if err := Check(usage, 0); err == nil {
		t.Fatal("want a config error for a zero max")
	}
}
