package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	const copyExitCode = 42
	tests := []struct {
		name         string
		args         []string
		wantExitCode int
		wantStdout   string
		wantStderr   string
	}{
		{name: "no arguments copy", wantExitCode: copyExitCode},
		{name: "long help", args: []string{"--help"}, wantStdout: helpText},
		{name: "short help", args: []string{"-h"}, wantStdout: helpText},
		{name: "mistyped help", args: []string{"--hlep"}, wantExitCode: 2, wantStderr: `unexpected arguments: ["--hlep"]`},
		{name: "help among others", args: []string{"--help", "now"}, wantExitCode: 2, wantStderr: "unexpected arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			copied := false
			exitCode := run(tt.args, &stdout, &stderr, func() int {
				copied = true
				return copyExitCode
			})
			if exitCode != tt.wantExitCode {
				t.Errorf("exit code = %d, want %d", exitCode, tt.wantExitCode)
			}
			if wantCopied := len(tt.args) == 0; copied != wantCopied {
				t.Errorf("copied = %t, want %t", copied, wantCopied)
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
