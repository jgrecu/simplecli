package main

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

func Test_run_versionFlag(t *testing.T) {
	for _, arg := range []string{"--version", "-version", "-v"} {
		t.Run(arg, func(t *testing.T) {
			var out bytes.Buffer

			if err := run([]string{arg}, &out); err != nil {
				t.Fatalf("run(%q) returned error: %v", arg, err)
			}

			want := "simplecli " + version + "\n"
			if got := out.String(); got != want {
				t.Errorf("run(%q) output = %q, want %q", arg, got, want)
			}
		})
	}
}

func Test_run_noArgs_printsSystemInfo(t *testing.T) {
	var out bytes.Buffer

	if err := run(nil, &out); err != nil {
		t.Fatalf("run(nil) returned error: %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"Operating System: " + runtime.GOOS,
		"Architecture: " + runtime.GOARCH,
		"Version: " + version,
		"Go Version: " + runtime.Version(),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q; got:\n%s", want, got)
		}
	}
}

func Test_run_unknownFlag_returnsError(t *testing.T) {
	var out bytes.Buffer

	if err := run([]string{"--bogus"}, &out); err == nil {
		t.Fatal("run(--bogus) returned nil error, want error")
	}
}
