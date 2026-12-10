package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// execCredential is what kubectl expects from a credential plugin (client.authentication.k8s.io/v1).
type execCredential struct {
	APIVersion string           `json:"apiVersion"`
	Kind       string           `json:"kind"`
	Status     clientCredential `json:"status"`
}

// clientCredential is an ExecCredential's status, and what Pinniped returns as a
// TokenCredentialRequest's status.credential.
type clientCredential struct {
	ClientCertificateData string `json:"clientCertificateData"`
	ClientKeyData         string `json:"clientKeyData"`
	ExpirationTimestamp   string `json:"expirationTimestamp"`
}

// expiry is when the credential expires; zero if that is unreadable.
func (c *execCredential) expiry() time.Time {
	t, _ := time.Parse(time.RFC3339, c.Status.ExpirationTimestamp)
	return t
}

// credential prints a client certificate for the VKS cluster in the signed-in user's name and VCF
// Automation groups, from the saved portal session token:
//
//  1. VCF Automation: a VksCredentialRequest for the cluster, posted to the CCI API with the
//     token, returns a JWT for that cluster only (five minutes). The vcf CLI does the same.
//  2. The cluster: a TokenCredentialRequest to its Pinniped Concierge, which trusts VCF Automation
//     for that cluster, returns the client certificate (about ten minutes).
//
// The certificate is kept in the state directory (mode 0600) and reused while more than a minute
// of it is left, so kubectl does not ask again on every command.
func (e *env) credential(w io.Writer) error {
	s, err := loadSettings(e.settingsFile)
	if err != nil {
		return err
	}
	if !s.hasCluster() {
		return fmt.Errorf("%s names no VKS cluster (CLUSTER, CLUSTER_UID, CLUSTER_SERVER)", e.settingsFile)
	}
	if c := e.state.readCredential(); c != nil && c.expiry().Sub(e.now()) > time.Minute {
		return json.NewEncoder(w).Encode(c)
	}
	ca, err := s.clusterCA()
	if err != nil {
		return err
	}
	token, err := e.state.readToken()
	if err != nil {
		return err
	}
	jwt, err := e.clusterToken(s, token)
	if err != nil {
		return err
	}
	cert, err := pinnipedLogin(s, ca, jwt)
	if err != nil {
		return err
	}
	c := &execCredential{APIVersion: "client.authentication.k8s.io/v1", Kind: "ExecCredential", Status: *cert}
	if err := e.state.saveCredential(c); err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(c)
}
