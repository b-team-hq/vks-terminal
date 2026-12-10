package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestKubeconfigPath: setup writes the file kubectl config would write.
func TestKubeconfigPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	a, b, c, sep := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c"), string(filepath.ListSeparator)
	os.WriteFile(b, nil, 0o600)
	for list, want := range map[string]string{a + sep + b + sep + c: b, a + sep + c: c, "": filepath.Join(dir, ".kube", "config")} {
		if got := kubeconfigPath(list); got != want {
			t.Errorf("KUBECONFIG=%s: %s, want %s", list, got, want)
		}
	}
}
