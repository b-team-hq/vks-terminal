package main

import (
	"testing"
)

// TestSettings: settings the page could not have written are refused. (Every other test reads good
// settings.)
func TestSettings(t *testing.T) {
	bad := map[string]string{
		"unbalanced":   "VCFA_URL='https://x\n",
		"special":      "VCFA_URL=https://x;rm\n",
		"http":         "VCFA_URL='http://x'\nNAMESPACE='n'\nNAMESPACE_ENDPOINT='/proxy/k8s/namespaces/n'\n",
		"no namespace": "VCFA_URL='https://x'\n",
		"no uid":       "VCFA_URL='https://x'\nNAMESPACE='n'\nNAMESPACE_ENDPOINT='/proxy/k8s/namespaces/n'\nCLUSTER='c'\n",
		"lowercase":    "vcfa_url='https://x'\n",
	}
	f := newFixture(t, "")
	for name, text := range bad {
		f.write("opt/vks-terminal.env", text)
		if _, err := loadSettings(f.e.settingsFile); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
