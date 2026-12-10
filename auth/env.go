package main

import (
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// env holds where the command reads and writes, so that tests can point it elsewhere.
type env struct {
	settingsFile string // KEY='value' lines written by the page
	state        state  // the portal token and the cached cluster credential
	kubeconfig   string // written by setup
	self         string // this executable, for the kubeconfig's credential plugin
	now          func() time.Time
	vcfaClient   httpDoer // VCF Automation, checked against the system CAs
}

func defaultEnv() *env {
	e := &env{
		settingsFile: getenv("VKS_TERMINAL_ENV", "/opt/vks-terminal/vks-terminal.env"),
		state:        state(getenv("VKS_TERMINAL_STATE", "/var/lib/vks-terminal")),
		kubeconfig:   kubeconfigPath(os.Getenv("KUBECONFIG")),
		now:          time.Now,
		vcfaClient:   &http.Client{Timeout: 30 * time.Second},
	}
	if self, err := os.Executable(); err == nil {
		e.self = self
	} else {
		e.self = "vks-terminal-auth"
	}
	return e
}

// kubeconfigPath is the file setup writes, chosen as kubectl config chooses the file to write: of
// the files in $KUBECONFIG, the first that exists, else the last; without $KUBECONFIG,
// ~/.kube/config.
func kubeconfigPath(list string) string {
	paths := filepath.SplitList(list)
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if len(paths) > 0 {
		return paths[len(paths)-1]
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kube", "config")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
