package main

import (
	"os"
	"strings"
	"testing"
)

func TestToken(t *testing.T) {
	f := newFixture(t, "")
	if code, _, stderr := f.run("", "token"); code != 1 || !strings.Contains(stderr, "no token") {
		t.Errorf("empty stdin: %d %q", code, stderr)
	}
	if code, _, _ := f.run("a b\n", "token"); code != 1 {
		t.Errorf("a token with a space was accepted")
	}
	long := strings.Repeat("a", 64<<10)
	if code, _, stderr := f.run(long+"a\n", "token"); code != 1 || !strings.Contains(stderr, "longer than 64 KiB") || f.read("state/portal-token") != "" {
		t.Errorf("a line over 64 KiB: %d %q", code, stderr)
	}
	if code, _, _ := f.run(long+"\n", "token"); code != 0 || f.read("state/portal-token") != long {
		t.Errorf("a line of 64 KiB was refused")
	}
	if code, _, stderr := f.run("eyJ.abc.def\r\n", "token"); code != 0 || f.read("state/portal-token") != "eyJ.abc.def" {
		t.Errorf("token: %d %s", code, stderr)
	}
	st, _ := os.Stat(f.path("state/portal-token"))
	dst, _ := os.Stat(f.path("state"))
	if st.Mode().Perm() != 0o600 || dst.Mode().Perm() != 0o700 {
		t.Errorf("modes: file %v, directory %v", st.Mode().Perm(), dst.Mode().Perm())
	}
}
