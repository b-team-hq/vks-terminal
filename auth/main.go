// Command vks-terminal-auth gives the tools in a VKS Terminal toolbox pod the signed-in portal
// user's identity, and nothing more. The VKS Terminal page keeps the user's VCF Automation session
// token in the pod (token); kubectl contexts use it directly for the vSphere Namespace, and through
// this command as a credential plugin for the VKS cluster (setup, credential).
//
// Copyright the VKS Terminal authors. Licensed under the Apache License, Version 2.0.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is set at build time (-ldflags "-X main.version=...").
var version = "dev"

const usage = `usage: vks-terminal-auth COMMAND

Commands (in a toolbox pod made by VKS Terminal):
  token       save the portal session token read from standard input (the page runs this)
  setup       write the kubectl contexts portal:<cluster> and portal:<vSphere Namespace>,
              unless the kubeconfig exists already (the pod's start runs this)
  credential  kubectl's credential plugin for portal:<cluster>: a short-lived client
              certificate from VCF Automation and the cluster's Pinniped Concierge
  status      how long the portal session and the cluster credential are valid
  version     print the version

Settings: $VKS_TERMINAL_ENV (default /opt/vks-terminal/vks-terminal.env), with the cluster's CA as
cluster-ca.crt next to it. State: $VKS_TERMINAL_STATE (default /var/lib/vks-terminal).
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, defaultEnv()))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, e *env) int {
	if len(args) != 1 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	var err error
	switch args[0] {
	case "token":
		err = e.token(stdin)
	case "setup":
		err = e.setup(stdout)
	case "credential":
		err = e.credential(stdout)
	case "status":
		err = e.status(stdout)
	case "version", "--version":
		fmt.Fprintln(stdout, "vks-terminal-auth", version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprint(stderr, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "vks-terminal-auth %s: %v\n", args[0], err)
		return 1
	}
	return 0
}
