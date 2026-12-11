package kubectl

import "time"

const credentialAPIVersion = "client.authentication.k8s.io/v1"

// ExecCredential is what kubectl expects from a credential plugin (client.authentication.k8s.io/v1).
type ExecCredential struct {
	APIVersion string           `json:"apiVersion"`
	Kind       string           `json:"kind"`
	Status     ClientCredential `json:"status"`
}

// ClientCredential is an ExecCredential's status, and what Pinniped returns as a
// TokenCredentialRequest's status.credential.
type ClientCredential struct {
	ClientCertificateData string `json:"clientCertificateData"`
	ClientKeyData         string `json:"clientKeyData"`
	ExpirationTimestamp   string `json:"expirationTimestamp"`
}

// NewExecCredential is the ExecCredential that gives kubectl the client credential c.
func NewExecCredential(c ClientCredential) *ExecCredential {
	return &ExecCredential{APIVersion: credentialAPIVersion, Kind: "ExecCredential", Status: c}
}

// Expiry is when the credential expires; zero if that is unreadable.
func (c *ExecCredential) Expiry() time.Time {
	t, _ := time.Parse(time.RFC3339, c.Status.ExpirationTimestamp)
	return t
}
