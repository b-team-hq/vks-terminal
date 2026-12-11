# Security

What VKS Terminal trusts, what it holds, and what it does not protect against. How the parts work
together is in [architecture.md](architecture.md).

## The user's identity, and nothing more

- **No credential of its own.** Every API call the page makes carries the signed-in user's own
  portal token, and the terminal uses the user's portal session cookie. The plugin can do only
  what the user's role allows, and adds no rights: users need their own rights to create pods and
  ConfigMaps, exec into pods and read Secrets in their vSphere Namespace. In the cluster, users get
  what its RBAC gives their VCF Automation groups.
- **The session token goes to the user's own pod.** The page gives the user's session token to the
  user's own toolbox pod, so that kubectl can act as the user ([the session
  token](architecture.md#the-session-token)).
- **No administrator kubeconfig.** A pod holds no administrator kubeconfig, so commands in the
  cluster run as the pod's user and the cluster's audit log names them.
- **Each endpoint checked against its own CA.** vks-terminal-auth trusts VCF Automation through the
  system CAs (plus `ca.crt`), and the cluster only through the cluster's own CA. Its state files
  and the kubeconfig have mode 600. Errors say what to do, such as connecting in VKS Terminal again
  when the session has expired.

## A pod per user is not a boundary

Each user gets their own toolbox pod per cluster, so files and shell history are not shared by
accident. But VCF has no per-pod permission to run commands in pods: anyone who may exec into pods
in the vSphere Namespace can reach another user's pod with kubectl, and what it holds:

| What | For how long | What it can do |
| --- | --- | --- |
| The user's portal session token | From when the user connects until an hour at most after they leave | Whatever the user can, anywhere in VCF Automation, not only in this vSphere Namespace |
| A cluster certificate in the user's name | Ten minutes at most | Whatever the user can in that cluster |

## Nothing secret in the plugin

`assets/config.json` holds the CA certificate and, if given, VCF Automation's address for pods. The
plugin's files are served only to signed-in users of the organizations it is published to.

That CA is what toolbox pods trust VCF Automation by. `install-plugin` takes it from `--ca`, or
from the chain VCF Automation sends: at once when the installing machine already trusts that
chain, otherwise only after the administrator has seen the root CA's name and SHA-256 fingerprint
and answered yes. Without `--ca`, the check is the administrator's: a machine between them and VCF
Automation at that moment could offer its own CA. Pass `--ca` where that matters.

## The add-on's installer

`install-addon` signs in as a vSphere administrator, to vCenter and to the Supervisor. It reads the
password without echo, or from `VSPHERE_PASSWORD`, and gives it to curl through a process
substitution, never on a command line. It ends its vCenter session when it exits.

It trusts vCenter and the Supervisor by the machine's CAs, by `--ca`, or by the root CA in
vCenter's own CA list (`/certs/download.zip`). That last one it uses at once when the machine
already trusts vCenter; otherwise only after the administrator has seen the CA's name and SHA-256
fingerprint and answered yes, which `--yes` does not answer. As with `install-plugin`, pass `--ca`
where a machine in the middle matters.

The Supervisor Service it installs is not signed, so vCenter installs it only as unverified, after
the administrator has said yes. What it applies on the Supervisor is the release's
`supervisor-service.yaml`, checked against the release's `SHA256SUMS`: the catalog's registration
and one AddonInstall, and no container images.

## What runs in the pod

- **Built once, checked, never downloaded at start.** The toolbox image's CLIs are pinned by
  checksum when it is built; nothing is downloaded or installed when the pod starts. The page
  passes the pod only its settings and CAs.
- **The vSphere Pod's security context** (checked on VCF 9.1.2):

  | | |
  | --- | --- |
  | Applied | `runAsNonRoot` with `runAsUser: 1000`, `readOnlyRootFilesystem`, all capabilities dropped, `allowPrivilegeEscalation: false` |
  | Not applied | The RuntimeDefault seccomp profile: the pod accepted it, but nothing enforced it |
  | Not prevented | A program copied into the writable volumes still runs |

## What the image build checks

| Download | Checked by |
| --- | --- |
| aqua | Its SHA-256 |
| Chisel, and the chisel-releases commit | Chisel's SHA-384, the commit archive's SHA-256 |
| Each CLI | Its checksum in its set's `aqua-checksums.json` (SHA-256; SHA-512 for yq), and where a project signs its releases, the signature too: Cosign for cmctl, imgpkg, kubectl and yq, SLSA provenance for argocd. Antrea publishes no checksum file; antctl's SHA-256 is the digest GitHub recorded for the uploaded file. |
| Ubuntu 24.04, the build stages' base | Its digest in the `Containerfile` |
| vks-terminal-auth | Not downloaded: built from the same commit, in the Go image pinned by its digest in `auth/Makefile`. A release builds its images with the vks-terminal-auth image it has just published, by digest. |

The Ubuntu packages are not pinned: Chisel takes each from Ubuntu's noble, noble-updates and
noble-security pockets, so every rebuild picks up Ubuntu's security fixes.

## Scanning the image

Scanners see the Ubuntu packages because `image/os/dpkg-status` writes, from Chisel's manifest, one
dpkg record per package in `/var/lib/dpkg/status.d/` (with the package's `Source`, which Ubuntu's
security data is keyed on), plus a `PACKAGE.md5sums` listing its files, as distroless images do.
Without the file lists, Grype matched binaries such as `/usr/bin/jq` and `gzip` against upstream
vulnerabilities that Ubuntu has patched.

## Licences and third-party code

- **VKS Terminal** is Broadcom's, under the Apache License 2.0 ([LICENSE](../LICENSE),
  [NOTICE](../NOTICE)). The plugin zip, the vks-terminal-auth archive and the toolbox images carry
  both.
- **vks-terminal-auth** uses Go's standard library only; its archive carries Go's licence, for the
  statically linked standard library.
- **The plugin** bundles xterm.js and its fit, Unicode 11 and WebGL add-ons (MIT);
  `3rdpartylicenses.txt` in the zip lists every bundled package. Its menu icon,
  `assets/terminal.svg`, is Clarity's `terminal` icon (MIT; the notice is in the file). Angular and
  rxjs come from the portal at run time; the zip carries copies only as a fallback.
- **No VCF Automation SDK code.** The plugin API, `@vcfa/container-hooks`, always comes from the
  portal, so the zip holds none of the SDK, which has its own licence.
- **The toolbox images** hold third-party software. `/usr/share/doc/vks-terminal/THIRD-PARTY` in
  each image says where every part's licence is:

  | Part | Licences | Where the image carries them |
  | --- | --- | --- |
  | The CLIs | Apache 2.0, except yq (MIT) | Each project's licence and notice files, in `/usr/share/doc/<cli>/`. [`image/licenses/update`](../image/licenses/update) takes them from each project's source at the version the image carries; CI checks them, and the build stops at a CLI without them. |
  | The Ubuntu packages | GPL, LGPL, BSD, MIT and others | Each package's `copyright` file, in `/usr/share/doc/<package>/`, which Canonical's slice definitions always include. The source of each is in Ubuntu's archive, by the source package and version in its dpkg record. |

  The CLIs are their projects' release binaries. Like those releases, the image carries each
  project's licence and notices, not those of the Go modules each binary is built from.
