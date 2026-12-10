package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
)

func TestCredential(t *testing.T) {
	fresh := execCredentialJSON("2026-12-10T12:10:00Z")
	cases := []struct{ name, cache, want string }{
		{"no cache", "", fresh},
		{"more than a minute left", execCredentialJSON("2026-12-10T12:01:01Z"), execCredentialJSON("2026-12-10T12:01:01Z")},
		{"a minute left", execCredentialJSON("2026-12-10T12:01:00Z"), fresh},
		{"broken cache", "{", fresh},
	}
	for _, tc := range cases {
		f := newClusterFixture(t, reply{}, reply{})
		if tc.cache != "" {
			f.write("state/cluster-credential.json", tc.cache)
		}
		if code, out, stderr := f.run("", "credential"); code != 0 || out != tc.want || f.read("state/cluster-credential.json") != tc.want {
			t.Errorf("%s: %d %q %s", tc.name, code, out, stderr)
		}
	}
}

func TestCredentialErrors(t *testing.T) {
	cases := []struct {
		vcfa, cluster reply
		want          string
	}{
		{reply{401, ""}, reply{}, "your portal session has expired"},
		{reply{404, `{"message":"cluster not found"}`}, reply{}, "refused a credential for cluster my-cluster: HTTP 404 cluster not found"},
		{reply{500, `{"status":{"message":"no such cluster"}}`}, reply{}, "refused a credential for cluster my-cluster: HTTP 500 no such cluster"},
		{reply{502, "<html>"}, reply{}, "refused a credential for cluster my-cluster: HTTP 502 Bad Gateway"},
		{reply{}, reply{403, `{"kind":"Status","status":"Failure","message":"forbidden"}`}, "cluster my-cluster refused the login: HTTP 403 forbidden"},
		{reply{}, reply{200, "<html>"}, "could not reach cluster my-cluster at https://127.0.0.1"},
		{reply{}, reply{201, `{"status":{"message":"authentication failed"}}`}, "refused the login: authentication failed (authenticator tm-vks-jwt-authenticator)"},
	}
	for _, tc := range cases {
		f := newClusterFixture(t, tc.vcfa, tc.cluster)
		if code, _, stderr := f.run("", "credential"); code != 1 || !strings.Contains(stderr, tc.want) {
			t.Errorf("want %q: %d %q", tc.want, code, stderr)
		}
	}
	// The cluster is checked against its own CA only.
	f := newClusterFixture(t, reply{}, reply{})
	f.write("opt/cluster-ca.crt", otherCA(t))
	if _, _, stderr := f.run("", "credential"); !strings.Contains(stderr, "could not reach cluster my-cluster") {
		t.Errorf("untrusted cluster: %q", stderr)
	}
}

// otherCA is a CA certificate (PEM) that signed none of the test servers' certificates.
func otherCA(t *testing.T) string {
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}
