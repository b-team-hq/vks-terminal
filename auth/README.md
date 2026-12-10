# vks-terminal-auth

The one program in a VKS Terminal toolbox pod that handles the user's credentials: it lets kubectl,
helm and k9s act **as the signed-in portal user**, without an API token or an administrator
kubeconfig. Go, standard library only, Apache 2.0 (`../LICENSE`). It is released on its own, and
the toolbox images carry it ([../image](../image/README.md)).

## Commands

- `token`, run by the page over exec: keeps the portal session token, one line of at most 64 KiB on
  standard input, in `$VKS_TERMINAL_STATE/portal-token`. The token is never in an address or a
  command line.
- `setup`, run by the pod's start: unless it exists, writes the kubeconfig `kubectl config` would
  write (of the files in `$KUBECONFIG`, the first that exists, else the last; without it,
  `~/.kube/config`). Its contexts: `portal:<cluster>`, the current one, through `credential`; and
  `portal:<vSphere Namespace>` (`portal:<vSphere Namespace>:namespace` if the names clash), through
  VCF Automation's proxy with the token file.
- `credential`, run by kubectl for `portal:<cluster>`: does what the `vcf` CLI's cluster kubeconfig
  does. A `VksCredentialRequest` to VCF Automation, with the session token, returns a JWT for the
  cluster (five minutes); a `TokenCredentialRequest` with that JWT to the cluster's Pinniped
  Concierge (JWTAuthenticator `tm-vks-jwt-authenticator`) returns a client certificate in the
  user's name and VCF Automation groups (ten minutes). The certificate is cached in
  `$VKS_TERMINAL_STATE/cluster-credential.json` while more than a minute of it is left.
- `status`, run by the user: how long the session and the cached certificate are valid, printing
  neither.
- `version`.

VCF Automation is trusted through the system CAs, the cluster only through its own CA. The state
files and the kubeconfig have mode 600. Errors say what to do, such as connecting in VKS Terminal
again when the session has expired.

## Settings

`$VKS_TERMINAL_ENV` (default `/opt/vks-terminal/vks-terminal.env`), written by the page and read,
never executed: `KEY='value'` lines, values only of `A-Z a-z 0-9 . _ : / @ + -`. Keys: `VCFA_URL`
(https), `ORG`, `PROJECT`, `NAMESPACE`, `NAMESPACE_ENDPOINT` (`/proxy/k8s/namespaces/…`),
`CLUSTER`, `CLUSTER_UID`, `CLUSTER_SERVER` (https), and optionally `PINNIPED_AUTHENTICATOR`. The
cluster's CA is `cluster-ca.crt` next to the file. The state is in `$VKS_TERMINAL_STATE` (default
`/var/lib/vks-terminal`).

## Build and release

`./build` (podman) vets, tests and builds in `golang:1.27.5`, pinned by digest, without network.
From `VERSION` it writes, reproducibly, `dist/vks-terminal-auth_<version>_linux_amd64.tar.gz` (the
static binary and its licences), `dist/SHA256SUMS`, and the image `vks-terminal-auth:<version>`
(`FROM scratch`: the archive's contents, labelled with its SHA-256). To release, push the image as
`<registry>/vks-terminal/vks-terminal-auth:<version>` and write its digest to `../image/auth.lock`.
A version is released once: when the archive changes, raise `VERSION`.

## Status

0.2.0, not yet tested on a live VCF. It differs from 0.1.0 in how `setup` chooses among several
`$KUBECONFIG` files, in the errors for answers that are not JSON, and in refusing a token line over
64 KiB, which 0.1.0 saved cut short.

0.1.0 was tested with VCF 9.1.2 and VKS 3.8.1 in a vSphere Pod as the page runs it, with an
organization administrator's portal session taken by `token`: in `portal:<cluster>`, `kubectl auth
whoami` answered as that user, with the user's VCF Automation groups. Not tested: a user with fewer
rights, and a session the page keeps current for more than an hour. Unit tests run each command
against fake VCF Automation and Pinniped servers.
