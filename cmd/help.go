package main

import (
	"fmt"
	"io"
)

const helpText = `Gmail Organizer copies the mail of one Gmail account into another.

Usage:
  worker          Copy, as the environment variables below say
  worker --help   Show this help, without connecting to anything

Required environment variables:
  SOURCE_ACCOUNT_USERNAME   Address of the account to copy from
  SOURCE_ACCOUNT_PASSWORD   App password of that account
  TARGET_ACCOUNT_USERNAME   Address of the account to copy into
  TARGET_ACCOUNT_PASSWORD   App password of that account

Optional environment variables:
  MAX_EMAILS     Copy at most this many messages; all of them by default
  DRY_RUN        Any value logs what a copy would change in messages, contents included, instead of changing them
  LOG_LEVEL      TRACE, DEBUG, INFO, WARN or ERROR; INFO by default
  JSON_LOGGING   true logs JSON instead of text
  OTEL_EXPORTER_OTLP_ENDPOINT
                 Where traces and metrics go
`

// run is the program's command line: it starts a copy only when given no arguments, so a mistyped one never does.
func run(args []string, stdout, stderr io.Writer, runCopy func() int) int {
	if len(args) == 0 {
		return runCopy()
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		if _, err := io.WriteString(stdout, helpText); err != nil {
			return 1
		}
		return 0
	}
	// Nothing is left to do about a failure to write to stderr.
	_, _ = fmt.Fprintf(stderr, "unexpected arguments: %q\n\n%s", args, helpText)
	return 2
}
