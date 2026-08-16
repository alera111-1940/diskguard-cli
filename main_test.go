package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/alera111-1940/diskguard-cli/internal/guard"
)

func fakeProbe(percent float64) probeFunc {
	return func(path string) (guard.Usage, error) {
		return guard.Usage{
			Path:       path,
			MountPoint: "/srv",
			Total:      1000,
			Free:       1000 - uint64(percent)*10,
			Percent:    percent,
		}, nil
	}
}

func failingProbe(string) (guard.Usage, error) {
	return guard.Usage{}, errors.New("cannot read mount table")
}

func TestRun(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		probe    probeFunc
		wantCode int
		wantOut  string
	}{
		{"under threshold", []string{"-max", "85", "/srv"}, fakeProbe(40), exitOK, "ok"},
		{"over threshold", []string{"-max", "70", "/srv"}, fakeProbe(88.4), exitExceeded, "over"},
		{"json report", []string{"-max", "85", "-json", "/srv"}, fakeProbe(40), exitOK, `"ok": true`},
		{"bad max", []string{"-max", "140", "/srv"}, fakeProbe(40), exitUsage, ""},
		{"missing path", []string{"-max", "85"}, fakeProbe(40), exitUsage, ""},
		{"probe failure", []string{"/srv"}, failingProbe, exitUsage, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr, tc.probe)
			if code != tc.wantCode {
				t.Fatalf("code = %d, want %d (stderr %q)", code, tc.wantCode, stderr.String())
			}
			if tc.wantOut != "" && !strings.Contains(stdout.String(), tc.wantOut) {
				t.Fatalf("stdout %q does not contain %q", stdout.String(), tc.wantOut)
			}
		})
	}
}
