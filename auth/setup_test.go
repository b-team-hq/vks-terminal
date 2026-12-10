package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	f := newFixture(t, clusterSettings("https://vcfa.example.com/", "https://192.0.2.10:6443/"))
	f.write("opt/cluster-ca.crt", "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n")
	if code, out, stderr := f.run("", "setup"); code != 0 || !strings.Contains(out, "portal:my-cluster (current) and portal:my-namespace") {
		t.Fatalf("setup: %d %q %q", code, out, stderr)
	}
	var got bytes.Buffer
	json.Compact(&got, []byte(f.read("home/.kube/config")))
	want := `{"apiVersion":"v1","kind":"Config",` +
		`"clusters":[{"name":"portal:my-cluster","cluster":{"server":"https://192.0.2.10:6443",` +
		`"certificate-authority-data":"LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUIKLS0tLS1FTkQgQ0VSVElGSUNBVEUtLS0tLQo="}},` +
		`{"name":"portal:my-namespace","cluster":{"server":"https://vcfa.example.com/proxy/k8s/namespaces/my-namespace"}}],` +
		`"users":[{"name":"portal:my-cluster","user":{"exec":{"apiVersion":"client.authentication.k8s.io/v1",` +
		`"command":"/usr/local/bin/vks-terminal-auth","args":["credential"],"interactiveMode":"Never"}}},` +
		`{"name":"portal:my-namespace","user":{"tokenFile":"` + f.path("state/portal-token") + `"}}],` +
		`"contexts":[{"name":"portal:my-cluster","context":{"cluster":"portal:my-cluster","user":"portal:my-cluster","namespace":"default"}},` +
		`{"name":"portal:my-namespace","context":{"cluster":"portal:my-namespace","user":"portal:my-namespace","namespace":"my-namespace"}}],` +
		`"current-context":"portal:my-cluster","preferences":{}}`
	if got.String() != want {
		t.Errorf("kubeconfig:\n%s\nwant:\n%s", got.String(), want)
	}
	// A kubeconfig that exists is kept.
	f.write("home/.kube/config", "kept")
	if f.run("", "setup"); f.read("home/.kube/config") != "kept" {
		t.Errorf("the existing kubeconfig changed")
	}
	// Without a cluster, the vSphere Namespace's context is the current one.
	g := newFixture(t, "VCFA_URL='https://v'\nNAMESPACE='n1'\nNAMESPACE_ENDPOINT='/proxy/k8s/namespaces/n1'\n")
	if code, _, _ := g.run("", "setup"); code != 0 || !strings.Contains(g.read("home/.kube/config"), `"current-context": "portal:n1"`) {
		t.Errorf("without a cluster: %q", g.read("home/.kube/config"))
	}
}
