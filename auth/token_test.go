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
	if code, _, stderr := f.run("eyJ.abc.def\r\n", "token"); code != 0 || f.read("state/portal-token") != "eyJ.abc.def" {
		t.Errorf("token: %d %s", code, stderr)
	}
	st, _ := os.Stat(f.path("state/portal-token"))
	dst, _ := os.Stat(f.path("state"))
	if st.Mode().Perm() != 0o600 || dst.Mode().Perm() != 0o700 {
		t.Errorf("modes: file %v, directory %v", st.Mode().Perm(), dst.Mode().Perm())
	}
}
