package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func runArgs(t *testing.T, input string, args ...string) string {
	t.Helper()
	c, err := parseArgs(args, io.Discard)
	if err != nil {
		t.Fatalf("parseArgs(%v): %v", args, err)
	}
	var out bytes.Buffer
	if err := run(c, strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestPerlStyleArgs(t *testing.T) {
	// humanReadable.pl usage: column first, then the unit the numbers are in.
	in := "4 a\n2048 b\n"
	if got := runArgs(t, in, "1", "K"); got != "4.0K a\n2.0M b\n" {
		t.Errorf("hr 1 K: %q", got)
	}
	if got := runArgs(t, "x 3072\n", "2"); got != "x 3.0K\n" {
		t.Errorf("hr 2: %q", got)
	}
}

func TestFlags(t *testing.T) {
	if got := runArgs(t, "1536 3000000\n", "-a", "--si"); got != "1.5k 3.0M\n" {
		t.Errorf("-a --si: %q", got)
	}
	if got := runArgs(t, "1.5G x\n", "-r"); got != "1610612736 x\n" {
		t.Errorf("-r: %q", got)
	}
	if got := runArgs(t, "1536", "-d", "0", "--suffix", "B"); got != "2KB" {
		t.Errorf("no trailing newline kept as is: %q", got)
	}
	if got := runArgs(t, "a 1024 2048\r\n", "-c", "2,3"); got != "a 1.0K 2.0K\r\n" {
		t.Errorf("CRLF and column list: %q", got)
	}
}

func TestBadArgs(t *testing.T) {
	for _, args := range [][]string{{"-c", "0"}, {"-c", "x"}, {"-u", "Q"}, {"-d", "-1"}} {
		if _, err := parseArgs(args, io.Discard); err == nil {
			t.Errorf("parseArgs(%v) should fail", args)
		}
	}
}
