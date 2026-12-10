package main

// newKubeconfig is the kubeconfig setup writes, with two contexts that act as the signed-in user:
//
//	portal:CLUSTER    the VKS cluster, checked against its CA (ca), through this command (self) as
//	                  a credential plugin; the current context
//	portal:NAMESPACE  the vSphere Namespace's Kubernetes API through VCF Automation's proxy, with
//	                  the saved token (tokenFile), which kubectl reads each time (client-go programs
//	                  such as helm and k9s read it again every minute and after a 401)
//
// Without a cluster, it has only the second, as the current context.
func newKubeconfig(s *settings, ca []byte, self, tokenFile string) kubeconfig {
	k := kubeconfig{APIVersion: "v1", Kind: "Config"}
	clusterCtx, namespaceCtx := contextNames(s)
	if clusterCtx != "" {
		plugin := &execConfig{APIVersion: "client.authentication.k8s.io/v1", Command: self, Args: []string{"credential"},
			InteractiveMode: "Never"}
		k.add(clusterCtx, kubeCluster{Server: s.ClusterServer, CertificateAuthorityData: ca}, kubeUser{Exec: plugin}, "default")
	}
	k.add(namespaceCtx, kubeCluster{Server: s.VCFAURL + s.NamespaceEndpoint}, kubeUser{TokenFile: tokenFile}, s.Namespace)
	return k
}

// contextNames are the kubectl contexts for the cluster (empty without one) and the vSphere
// Namespace; the latter gets ":namespace" if both have the same name.
func contextNames(s *settings) (cluster, namespace string) {
	namespace = "portal:" + s.Namespace
	if s.hasCluster() {
		cluster = "portal:" + s.Cluster
		if cluster == namespace {
			namespace += ":namespace"
		}
	}
	return cluster, namespace
}

// A kubeconfig, as much of it as setup writes (kubectl reads JSON as well as YAML).
type kubeconfig struct {
	APIVersion     string         `json:"apiVersion"`
	Kind           string         `json:"kind"`
	Clusters       []namedCluster `json:"clusters"`
	Users          []namedUser    `json:"users"`
	Contexts       []namedContext `json:"contexts"`
	CurrentContext string         `json:"current-context"`
	Preferences    struct{}       `json:"preferences"`
}

// add adds a cluster, a user and a context, all called name; the first context added is current.
func (k *kubeconfig) add(name string, c kubeCluster, u kubeUser, k8sNamespace string) {
	k.Clusters = append(k.Clusters, namedCluster{name, c})
	k.Users = append(k.Users, namedUser{name, u})
	k.Contexts = append(k.Contexts, namedContext{name, kubeContext{Cluster: name, User: name, Namespace: k8sNamespace}})
	if k.CurrentContext == "" {
		k.CurrentContext = name
	}
}

type namedCluster struct {
	Name    string      `json:"name"`
	Cluster kubeCluster `json:"cluster"`
}

type kubeCluster struct {
	Server                   string `json:"server"`
	CertificateAuthorityData []byte `json:"certificate-authority-data,omitempty"`
}

type namedUser struct {
	Name string   `json:"name"`
	User kubeUser `json:"user"`
}

// kubeUser is how kubectl authenticates: with a credential plugin or a token file.
type kubeUser struct {
	Exec      *execConfig `json:"exec,omitempty"`
	TokenFile string      `json:"tokenFile,omitempty"`
}

type execConfig struct {
	APIVersion      string   `json:"apiVersion"`
	Command         string   `json:"command"`
	Args            []string `json:"args"`
	InteractiveMode string   `json:"interactiveMode"`
}

type namedContext struct {
	Name    string      `json:"name"`
	Context kubeContext `json:"context"`
}

type kubeContext struct {
	Cluster   string `json:"cluster"`
	User      string `json:"user"`
	Namespace string `json:"namespace"`
}
