package main

import (
	"os"
	"strings"
	"testing"
)

const (
	known   = "../../testdata/sk-tatrabanka/bmail/credit-2026.eml"
	unknown = "main.go"
)

func TestRunGoesOnAfterABrokenFile(t *testing.T) {
	var stdout, stderr strings.Builder

	code := run([]string{unknown, known, known}, nil, &stdout, &stderr)

	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}

	if lines := strings.Count(stdout.String(), `{"bank":"sk-tatrabanka","format":"bmail",`); lines != 2 {
		t.Errorf("%d notices, want 2: %s", lines, stdout.String())
	}

	if !strings.HasPrefix(stderr.String(), "bmail: main.go: ") {
		t.Errorf("the error does not name the file: %s", stderr.String())
	}
}

func TestRunReadsStdin(t *testing.T) {
	mail, err := os.Open(known)
	if err != nil {
		t.Fatal(err)
	}
	defer mail.Close() //nolint:errcheck // the file was only read

	var stdout, stderr strings.Builder

	code := run(nil, mail, &stdout, &stderr)

	if code != 0 || strings.Count(stdout.String(), "\n") != 1 {
		t.Errorf("exit code %d, output %q, error %q", code, stdout.String(), stderr.String())
	}
}
