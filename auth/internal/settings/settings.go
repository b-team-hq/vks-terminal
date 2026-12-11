// Package settings reads a toolbox pod's settings: the KEY='value' lines the VKS Terminal page
// writes, and the cluster's CA next to them.
package settings

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Settings are the pod's settings, which the VKS Terminal page writes as KEY='value' lines (the
// values never contain a quote: the page allows only [A-Za-z0-9._:/@+-]).
type Settings struct {
	VCFAURL           string // VCF Automation, as the pod reaches it
	Org               string
	Project           string
	Namespace         string // the vSphere Namespace
	NamespaceEndpoint string // its Kubernetes API through VCF Automation: /proxy/k8s/namespaces/...
	Cluster           string // the VKS cluster; empty for a toolbox without one
	ClusterUID        string
	ClusterServer     string // https://address:6443
	Authenticator     string // the cluster's Pinniped JWTAuthenticator
	dir               string // the settings file's directory (cluster-ca.crt)
}

var (
	settingKey = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
	safeValue  = regexp.MustCompile(`^[A-Za-z0-9._:/@+-]*$`) // what the page allows
)

// Load reads the settings file and checks that it names a vSphere Namespace, and a cluster
// completely or not at all.
func Load(path string) (*Settings, error) {
	values, err := readKeyValues(path)
	if err != nil {
		return nil, err
	}
	s := &Settings{
		VCFAURL:           strings.TrimRight(values["VCFA_URL"], "/"),
		Org:               values["ORG"],
		Project:           values["PROJECT"],
		Namespace:         values["NAMESPACE"],
		NamespaceEndpoint: values["NAMESPACE_ENDPOINT"],
		Cluster:           values["CLUSTER"],
		ClusterUID:        values["CLUSTER_UID"],
		ClusterServer:     strings.TrimRight(values["CLUSTER_SERVER"], "/"),
		Authenticator:     values["PINNIPED_AUTHENTICATOR"],
		dir:               filepath.Dir(path),
	}
	if s.Authenticator == "" {
		s.Authenticator = "tm-vks-jwt-authenticator"
	}
	switch {
	case !strings.HasPrefix(s.VCFAURL, "https://"):
		return nil, fmt.Errorf("%s: VCFA_URL is not an https:// address", path)
	case s.Namespace == "" || !strings.HasPrefix(s.NamespaceEndpoint, "/proxy/k8s/namespaces/"):
		return nil, fmt.Errorf("%s has no vSphere Namespace (NAMESPACE, NAMESPACE_ENDPOINT)", path)
	case s.Cluster != "" && (s.ClusterUID == "" || !strings.HasPrefix(s.ClusterServer, "https://")):
		return nil, fmt.Errorf("%s: cluster %s needs CLUSTER_UID and an https:// CLUSTER_SERVER", path, s.Cluster)
	}
	return s, nil
}

// readKeyValues reads KEY='value' lines (the quotes are optional), skipping blank lines and
// # comments. A value may hold only the characters the page allows.
func readKeyValues(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("no settings: %w", err)
	}
	defer f.Close()
	values := map[string]string{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || !settingKey.MatchString(key) {
			return nil, fmt.Errorf("%s line %d: not KEY=value", path, n)
		}
		if strings.HasPrefix(value, "'") {
			if len(value) < 2 || !strings.HasSuffix(value, "'") || strings.Count(value, "'") != 2 {
				return nil, fmt.Errorf("%s line %d: unbalanced quotes", path, n)
			}
			value = value[1 : len(value)-1]
		}
		if !safeValue.MatchString(value) {
			return nil, fmt.Errorf("%s line %d: %s has characters a setting cannot have", path, n, key)
		}
		values[key] = value
	}
	return values, sc.Err()
}

// HasCluster is whether the toolbox is for a VKS cluster, not only a vSphere Namespace.
func (s *Settings) HasCluster() bool { return s.Cluster != "" }

// ClusterCAFile is where the page puts the cluster's CA: cluster-ca.crt next to the settings.
func (s *Settings) ClusterCAFile() string { return filepath.Join(s.dir, "cluster-ca.crt") }

// ClusterCA is the cluster's CA certificate(s), PEM.
func (s *Settings) ClusterCA() ([]byte, error) {
	ca, err := os.ReadFile(s.ClusterCAFile())
	if err == nil && !strings.Contains(string(ca), "BEGIN CERTIFICATE") {
		err = errors.New("not a PEM certificate")
	}
	if err != nil {
		return nil, fmt.Errorf("there is no CA for cluster %s (%s): %w", s.Cluster, s.ClusterCAFile(), err)
	}
	return ca, nil
}
