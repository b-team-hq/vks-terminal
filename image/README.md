# VKS toolbox images

Container images with the toolbox's CLIs, for the toolbox pods the VKS Terminal page
([../portal](../portal/README.md)) creates. Each image is built and checked once, so a pod starts
with everything in place: nothing is downloaded or installed when it starts.

There is **one image per Kubernetes minor version**, tagged with it and with VKS Terminal's version
([../VERSION](../VERSION)): `vks-terminal:1.34-0.6.0` to `vks-terminal:1.37-0.6.0`. The portal
plugin of the same version asks for them ([../README.md](../README.md#versions)). A cluster's toolbox
uses the image for the Kubernetes version the cluster runs,
and that image's `kubectl`, `antctl` and `calicoctl` are the versions for it. Nothing in the image
asks the cluster or switches versions. The page takes the image repository from the cluster's
vks-terminal add-on ([../addon](../addon/README.md)), such as
`registry.example.com/vks-terminal/vks-terminal`.

## What is in an image

The layers, in the order they stack:

| Layer | Contents | Same in every image |
| --- | --- | --- |
| Operating system | Chiselled Ubuntu 24.04 (below), about 48 MB | yes |
| Toolbox files | `toolbox-start`, `toolbox-info`, the login shell's setup, and in `/usr/local/share/vks-terminal` the CLI sets (`clis/`) and `auth.lock` the image was built from | yes |
| Shared CLIs | helm, k9s, argocd, imgpkg, kctrl, yq; istioctl, velero, cilium, hubble, cmctl | yes |
| vks-terminal-auth | `/usr/local/bin/vks-terminal-auth`, and its licences in `/usr/share/doc/vks-terminal-auth` (two layers) | yes |
| CLIs for one Kubernetes version | kubectl, antctl, calicoctl | no |

Each CLI comes with its bash completion, where it can write one, and a file with its version that
`toolbox-info` reads (in `/usr/local/share/vks-terminal/versions`). An image is about 1.4 GB
unpacked; all but about 200 MB of it is in the shared layers, so a registry or a node that has one
image stores the others' shared part only once.

**Chiselled Ubuntu 24.04, close to a scratch image.** The image is `FROM scratch`, with a root
filesystem cut from Ubuntu packages by Canonical's [Chisel](https://github.com/canonical/chisel):
only the files of the slices listed in the `Containerfile` (bash, dash, coreutils, grep, sed, gawk,
findutils, diffutils, tar, gzip, procps, setsid, jq, less, vim-tiny, dtach, bash-completion,
CA certificates, terminal definitions, the C.UTF-8 locale). That is 52 packages, with no apt, no
dpkg and no package manager of any kind. There is no curl either: vks-terminal-auth makes the HTTP
requests the toolbox needs, and curl would add 26 packages. Two slice definitions are ours
(`os/slices/`), for dtach and bash-completion, which Canonical's
[chisel-releases](https://github.com/canonical/chisel-releases) do not define.

**vks-terminal-auth** ([../auth](../auth/README.md)) is released on its own, as a tarball and a
scratch image holding it. `auth.lock` names that image by digest, and the build copies the binary
and its licences from it, so the image carries exactly the published release.

## Which CLI versions

The sets in `clis/` say which versions each image gets: `clis/all/aqua.yaml` for every image, and
`clis/1.34/aqua.yaml` to `clis/1.37/aqua.yaml` for the image of that Kubernetes version. The comment
next to each CLI says which version line it follows. The lines were read 2026-12-10 from a VCF 9.1.2
Supervisor: Kubernetes releases v1.34.1 to v1.37.2, and add-on repository `vks-addons`
3.7.0-20260723.

- **Tied to the Kubernetes version:** each Kubernetes release carries one Antrea and one Calico
  version (its bootstrap packages; each antrea and calico add-on release is constrained to one
  Kubernetes release). All releases of one Kubernetes minor version carry the same Antrea and Calico
  minor version:

  | Image | kubectl | antctl (Antrea) | calicoctl (Calico) |
  | --- | --- | --- | --- |
  | 1.34 | 1.34 | 2.4 | 3.30 |
  | 1.35 | 1.35 | 2.5 | 3.30 |
  | 1.36 | 1.36 | 2.6 | 3.31 |
  | 1.37 | 1.37 | 2.7 | 3.32 |

- **Not tied to it:** the istio, velero, cilium and cert-manager add-ons have no Kubernetes
  constraint, so every image gets the CLI for the newest version the catalog offers: istioctl 1.30,
  velero 1.18, hubble 1.19, and the latest cilium-cli and cmctl (each supports a range of versions).
  The catalog also offers Istio 1.28; this image's istioctl is two minor versions newer than that.
- **The rest** (helm, k9s, argocd, imgpkg, kctrl, yq): the latest release.

## Running it

The image runs as user `toolbox` (1000) and works with a read-only root filesystem. The pod needs:

- the image whose tag is the cluster's Kubernetes minor version (from the cluster's
  `spec.topology.version`, such as `v1.36.6+vmware.2` for `1.36`) and the portal plugin's version,
  such as `1.36-0.6.0`. A cluster upgraded to a new minor version needs a new toolbox pod;
- writable volumes (emptyDir) at `/var/lib/vks-terminal`, `/home/toolbox` and `/tmp`;
- its settings (`vks-terminal.env`, `ca.crt`, `cluster-ca.crt`) at `/opt/vks-terminal`, from the
  page's ConfigMap.

`toolbox-start`, the container's command, checks the writable volumes and writes the CA bundle (the
image's public CAs plus `ca.crt`). In a pod made by the page, it also writes the kubectl contexts
(`vks-terminal-auth setup`). Then it prints `vks-terminal: ready`, or `vks-terminal: install failed`
when a volume is not writable; the page waits for one of them in the pod's log. It stays up as the
pod's first process.

The page runs each user's shell as `bash -l` under dtach (`/tmp/vks-terminal/<user>`), so the
shell outlives the connection. The command that starts it also uses `ps`, `setsid` and `stty`, so
the image keeps those. A login shell first shows two lines (`toolbox-info --brief`): the cluster,
its vSphere Namespace and Kubernetes version, and a pointer to `toolbox-info`, which describes the
toolbox in full: the CLIs and their versions, and in a page's pod the kubectl contexts that act as
the user.

The image sets:

| Variable | Value | For |
| --- | --- | --- |
| `VKS_TERMINAL_KUBERNETES` | the image's Kubernetes version, such as `1.36` | `toolbox-info` |
| `VKS_TERMINAL_ENV` | `/opt/vks-terminal/vks-terminal.env` | the pod's settings, which `toolbox-start`, `toolbox-info` and vks-terminal-auth read |
| `KUBECONFIG` | `/home/toolbox/.kube/config` | the CLIs; `vks-terminal-auth setup` writes it |
| `SSL_CERT_FILE` | `/var/lib/vks-terminal/ca-certificates.crt` | every Go CLI; `toolbox-start` writes it |
| `DATASTORE_TYPE` | `kubernetes` | calicoctl, which reads Calico through the Kubernetes API |
| `EDITOR`, `VISUAL` | `vi` (vim-tiny) | `kubectl edit` and the like |
| `PAGER`, `LESS` | `less`, `-R` (colours shown) | the CLIs that page their output |

In a vSphere Pod (checked on VCF 9.1.2):

- **Applied:** `runAsNonRoot` with `runAsUser: 1000`, `readOnlyRootFilesystem`, all capabilities
  dropped, and `allowPrivilegeEscalation: false`.
- **Not applied:** the RuntimeDefault seccomp profile. The pod accepted it, but nothing enforced it.
- **Not prevented:** a program copied into the writable volumes still runs.

## Build

```bash
./build                                    # every image: vks-terminal:1.34-<version> ... :1.37-<version>
./build vks-terminal 1.36                   # one image
./build registry.example.com/vks-terminal/vks-terminal  # tagged for the repository the add-on names
```

`build` runs `podman build` for linux/amd64 once per set in `clis/`, with `KUBERNETES`, `VERSION`
(from `../VERSION`) and the build arguments in `auth.lock`: `AUTH_IMAGE` (the vks-terminal-auth release image, by digest) and
`AUTH_VERSION`. `AUTH_IMAGE` and `AUTH_VERSION` in the environment name another release, such as a
local build of [../auth](../auth/README.md):

```bash
AUTH_IMAGE=localhost/vks-terminal-auth:0.2.0 AUTH_VERSION=0.2.0 ./build vks-terminal 1.36
```

To publish, push each tag (`podman push`) to the repository that the clusters' vks-terminal add-on
names ([../addon](../addon/README.md)). A release (tag `v<version>`) does that from GitHub Actions,
together with the plugin and the add-on of the same version ([../README.md](../README.md#releases)).

The build checks everything it downloads:

- Ubuntu 24.04, the build stages' base, by its digest in the `Containerfile`;
- Chisel by its SHA-384, and the chisel-releases commit by its SHA-256;
- aqua by its SHA-256;
- each CLI by its checksum in its set's `aqua-checksums.json` (SHA-256; SHA-512 for yq), and
  where a project signs its releases, by the signature too (Cosign for kubectl, cmctl, imgpkg and
  yq; SLSA provenance for argocd). Antrea publishes no checksum file; antctl's SHA-256 is the
  digest GitHub recorded for the uploaded file;
- vks-terminal-auth by its image digest in `auth.lock`.

The Ubuntu packages are not pinned: Chisel takes each from Ubuntu's noble, noble-updates and
noble-security pockets, so every rebuild picks up Ubuntu's security fixes.

The `Containerfile` labels each image with its Kubernetes version (`vks-terminal.kubernetes`), the
add-on repository its CLI versions follow (`vks-terminal.catalog`) and the vks-terminal-auth version
(`vks-terminal.auth`).

## Test

```bash
./test                                     # every image, as build tags them: vks-terminal:1.34-<version> ...
./test vks-terminal 1.36                    # one image
```

`test` starts each image as the VKS Terminal page starts it (user 1000 without privileges, a
read-only root filesystem, writable `/var/lib/vks-terminal`, `/home/toolbox` and `/tmp` only, no
network),
with the settings in `tests/settings` (neutral values and two test CAs). It waits for
`vks-terminal: ready`, then [goss](https://github.com/goss-org/goss) checks the running toolbox from
inside, mounted from the image goss's release publishes (pinned by digest in `test`):

- `tests/start.yaml`: what `toolbox-start` leaves: the CA bundle, kubectl's context, the
  environment, and that the image is for its tag's Kubernetes version;
- `tests/shell.yaml`: what a user's shell needs and shows: the login shell's first lines,
  `toolbox-info`, bash completion, and the commands the page's shell command uses;
- `tests/clis.yaml`: every CLI runs, and kubectl is the tag's version;
- `tests/scanners.yaml`: the dpkg records scanners read.

Then it starts each image once more without its writable volumes, where it must print
`vks-terminal: install failed`.

## Updating the CLIs

[aqua](https://aquaproj.github.io) installs the CLIs when an image is built. Most are defined in
aqua's standard registry, at the version each set pins (`ref`); antctl and kctrl, which it lacks,
are defined in `clis/aqua-registry.yaml`, which `clis/aqua-policy.yaml` lets aqua use.

To take new releases, from this directory (`aqua update` asks GitHub's API; set `GITHUB_TOKEN` if it
hits the rate limit):

```bash
export AQUA_POLICY_CONFIG=$PWD/clis/aqua-policy.yaml # lets aqua use clis/aqua-registry.yaml
aqua -c clis/all/aqua.yaml update                    # the latest-release CLIs, and the registry
aqua -c clis/1.36/aqua.yaml update -r                # the registry of a Kubernetes version's set
aqua -c clis/1.36/aqua.yaml update-checksum --prune  # then, for each set that changed
```

`aqua update` leaves a package with a `version:` field alone: such a package follows a version line,
so set it by hand to that line's newest patch release. Review the diff of the `aqua.yaml` and
`aqua-checksums.json` files and build again.

- **A new catalog** can move a version line. Its name and date are in three places: the header of
  `clis/all/aqua.yaml`, "Which CLI versions" above, and the `vks-terminal.catalog` label in the
  `Containerfile`.
- **A new Kubernetes minor version** is a new set: copy the newest set to `clis/1.38`, set its
  versions, and write its checksums. `build` builds an image for every set.

aqua cannot keep a package on the newest patch release of its line by itself; doing that unattended
would take Renovate (with aqua's preset and a rule per line) on a hosted repository.

## Scanning

Scanners see the Ubuntu packages because `os/dpkg-status` writes, from Chisel's manifest, one dpkg
record per package in `/var/lib/dpkg/status.d/` (with the package's `Source`, which Ubuntu's
security data is keyed on), plus a `PACKAGE.md5sums` listing its files, as distroless images do.
Without the file lists, Grype matched binaries such as `/usr/bin/jq` and `gzip` against upstream
vulnerabilities that Ubuntu has patched.

## Files

| File | What it does |
| --- | --- |
| [`Containerfile`](Containerfile) | The image, stage by stage |
| [`build`](build) | Builds one image per CLI set |
| [`test`](test) | Tests each image as the page runs it |
| [`tests/`](tests/) | The goss tests (`goss.yaml` and the files it includes) and the pod's settings for them (`settings/`) |
| [`auth.lock`](auth.lock) | The vks-terminal-auth release the images carry, by digest |
| [`clis/`](clis/) | The CLI sets, each an `aqua.yaml` and its `aqua-checksums.json`: `all/` for every image, `1.34/` to `1.37/` for one Kubernetes version. `aqua-registry.yaml` defines antctl and kctrl, and `aqua-policy.yaml` lets aqua use it |
| [`os/slices/`](os/slices/) | The Chisel slices for dtach and bash-completion |
| [`os/dpkg-status`](os/dpkg-status) | Writes the dpkg records that scanners read |
| [`overlay/`](overlay/) | Files the image carries as they are: `toolbox-start` (`usr/local/sbin`), `toolbox-info` (`usr/local/bin`) and the login shell's setup (`etc/profile`, `etc/profile.d/vks-terminal.sh`) |
