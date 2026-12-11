package cli

import (
	"strings"
	"testing"
)

// TestRun: the exit codes, and the commands that need no settings.
func TestRun(t *testing.T) {
	f := newFixture(t, "")
	f.e.version = "1.2.3"
	if code, out, _ := f.run("", "version"); code != 0 || out != "vks-terminal-auth 1.2.3\n" {
		t.Errorf("version: %d %q", code, out)
	}
	if code, out, _ := f.run("", "help"); code != 0 || !strings.HasPrefix(out, "usage: vks-terminal-auth COMMAND") {
		t.Errorf("help: %d %q", code, out)
	}
	for _, args := range [][]string{nil, {"nonsense"}, {"token", "extra"}} {
		if code, _, stderr := f.run("", args...); code != 2 || !strings.HasPrefix(stderr, "usage:") {
			t.Errorf("%q: %d %q", args, code, stderr)
		}
	}
	if code, _, stderr := f.run("", "setup"); code != 1 || !strings.HasPrefix(stderr, "vks-terminal-auth setup: ") {
		t.Errorf("a failing command: %d %q", code, stderr)
	}
}
