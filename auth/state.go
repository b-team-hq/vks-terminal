package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// state is the state directory: the portal session token and the cached cluster credential, each
// with mode 0600.
type state string

func (d state) tokenFile() string      { return filepath.Join(string(d), "portal-token") }
func (d state) credentialFile() string { return filepath.Join(string(d), "cluster-credential.json") }

// readToken is the saved portal session token.
func (d state) readToken() (string, error) {
	b, err := os.ReadFile(d.tokenFile())
	if errors.Is(err, os.ErrNotExist) || (err == nil && strings.TrimSpace(string(b)) == "") {
		return "", errors.New("there is no portal session in this toolbox yet: open it in VKS Terminal")
	}
	return strings.TrimSpace(string(b)), err
}

func (d state) saveToken(token string) error { return writeFile(d.tokenFile(), []byte(token), 0o600) }

// readCredential is the cached cluster credential, or nil if there is none with a readable expiry.
func (d state) readCredential() *execCredential {
	var c execCredential
	if b, err := os.ReadFile(d.credentialFile()); err != nil || json.Unmarshal(b, &c) != nil || c.expiry().IsZero() {
		return nil
	}
	return &c
}

func (d state) saveCredential(c *execCredential) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return writeFile(d.credentialFile(), append(b, '\n'), 0o600)
}
