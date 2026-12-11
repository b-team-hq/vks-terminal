package settings

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoad: good settings load; settings the page could not have written are refused.
func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vks-terminal.env")
	write := func(text string) {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("# the page's settings\nVCFA_URL='https://vcfa.example.com/'\nNAMESPACE='n'\n" +
		"NAMESPACE_ENDPOINT='/proxy/k8s/namespaces/n'\nCLUSTER=c\nCLUSTER_UID='u'\nCLUSTER_SERVER='https://c:6443'\n")
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.VCFAURL != "https://vcfa.example.com" || s.Cluster != "c" || s.Authenticator != "tm-vks-jwt-authenticator" ||
		s.ClusterCAFile() != filepath.Join(filepath.Dir(path), "cluster-ca.crt") {
		t.Errorf("loaded %+v", s)
	}

	bad := map[string]string{
		"unbalanced":   "VCFA_URL='https://x\n",
		"special":      "VCFA_URL=https://x;rm\n",
		"http":         "VCFA_URL='http://x'\nNAMESPACE='n'\nNAMESPACE_ENDPOINT='/proxy/k8s/namespaces/n'\n",
		"no namespace": "VCFA_URL='https://x'\n",
		"no uid":       "VCFA_URL='https://x'\nNAMESPACE='n'\nNAMESPACE_ENDPOINT='/proxy/k8s/namespaces/n'\nCLUSTER='c'\n",
		"lowercase":    "vcfa_url='https://x'\n",
	}
	for name, text := range bad {
		write(text)
		if _, err := Load(path); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
