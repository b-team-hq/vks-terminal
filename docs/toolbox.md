# The toolbox

What a toolbox image holds, and why. To build or change the images, see
[image/README.md](../image/README.md).

## The tools

| Tools | Versions |
| --- | --- |
| antctl, calicoctl, kubectl | Those of the cluster's Kubernetes version ([below](#which-versions)) |
| argocd, imgpkg, kctrl | Latest release; [in place of the vcf CLI](#in-place-of-the-vcf-cli) |
| cilium, cmctl, hubble, istioctl, velero | The CLIs for VKS's add-ons, for the newest version the VKS catalog offers |
| helm, k9s, yq | Latest release |
| bash, coreutils, dtach, findutils, gawk, grep, jq, less, procps, sed, tar, vim-tiny, … | Ubuntu 24.04's, with every rebuild |

Each CLI comes with its bash completion, where it can write one. `toolbox-info` lists every CLI
and its version.

## In place of the vcf CLI

The toolbox has no `vcf` CLI: the portal session gives kubectl the user's identity, which was the
`vcf` CLI's main job there. Of the `vcf` CLI's 13 public plugins (VCF CLI 9.1.2), three are
upstream CLIs packaged for it, and the image carries those upstream CLIs instead:

| Upstream CLI | In place of | Notes |
| --- | --- | --- |
| `argocd` | `vcf argocd` | Argo CD's own CLI, which the plugin embeds; the plugin's own `instance` command has no counterpart. Logs in to an Argo CD server, or works through kubectl's context with `--core`. |
| `imgpkg` | `vcf imgpkg` | Carvel imgpkg. |
| `kctrl` | `vcf package` (deprecated in favor of `vcf addon`) | Carvel kapp-controller's CLI, whose `package` commands the plugin offers. Uses kubectl's context, so it acts as the user. |

The other ten (addon, cluster, kubernetes-release, mirror, namespaces, pais, registry-secret,
secret, telemetry, vm) are VMware's own, with no upstream CLI behind them, and have no replacement
in the pod: use the portal, or kubectl on the objects in `portal:<vSphere Namespace>`. None of the
plugins downloads another CLI when it runs; the download addresses in them belong to libraries
they embed.

## Which versions

The sets in `image/clis/` decide: `all/aqua.yaml` for every image, and `1.34/aqua.yaml` to
`1.37/aqua.yaml` for the image of that Kubernetes version. The comment next to each CLI says which
version line it follows. The lines were read on 2026-12-10 from a VCF 9.1.2 Supervisor: Kubernetes
releases v1.34.1 to v1.37.2, and add-on repository `vks-addons` 3.7.0-20260723.

**Tied to the Kubernetes version.** Each Kubernetes release carries one Antrea and one Calico
version (its bootstrap packages; each antrea and calico add-on release is constrained to one
Kubernetes release). All releases of one Kubernetes minor version carry the same Antrea and Calico
minor version:

| Image | kubectl | antctl (Antrea) | calicoctl (Calico) |
| --- | --- | --- | --- |
| 1.34 | 1.34 | 2.4 | 3.30 |
| 1.35 | 1.35 | 2.5 | 3.30 |
| 1.36 | 1.36 | 2.6 | 3.31 |
| 1.37 | 1.37 | 2.7 | 3.32 |

**Not tied to it.** The cert-manager, cilium, istio and velero add-ons have no Kubernetes
constraint, so every image gets the CLI for the newest version the catalog offers: istioctl 1.30,
velero 1.18, hubble 1.19, and the latest cilium-cli and cmctl (each supports a range of versions).
A cluster running the catalog's Istio 1.28 gets istioctl 1.30 too, two minor versions newer; Istio's
documentation says which istioctl versions a mesh supports.

**The rest** (argocd, helm, imgpkg, k9s, kctrl, yq): the latest release.

## The image's layers

| Layer | Contents | Same in every image |
| --- | --- | --- |
| Operating system | Chiselled Ubuntu 24.04 ([below](#chiselled-ubuntu)), about 48 MB | Yes |
| Toolbox files | `toolbox-start`, `toolbox-info`, the login shell's setup, `/usr/share/doc/vks-terminal/THIRD-PARTY`, and in `/usr/local/share/vks-terminal` the CLI sets the image was built from | Yes |
| Shared CLIs | argocd, cilium, cmctl, helm, hubble, imgpkg, istioctl, k9s, kctrl, velero, yq, each with its licence in `/usr/share/doc/<cli>` | Yes |
| vks-terminal-auth | `/usr/local/bin/vks-terminal-auth`, and VKS Terminal's licence and notice and Go's licence in `/usr/share/doc/vks-terminal` (two layers) | Yes |
| CLIs for one Kubernetes version | antctl, calicoctl, kubectl, each with its licence | No |

An image is about 1.4 GB unpacked; all but about 200 MB of it is in the shared layers, so a
registry or a node that has one image stores the others' shared part only once. (The build dates
every file 1970, so that builds of the same sources give the same layers.) The build copies
vks-terminal-auth and the licence files from the vks-terminal-auth image of the same version:
built from `auth/` first, or in a release the image the release has just published, by digest.

## Chiselled Ubuntu

The image is `FROM scratch`, with a root filesystem cut from Ubuntu packages by Canonical's
[Chisel](https://github.com/canonical/chisel): only the files of the slices the `Containerfile`
lists. That is 52 packages, with no apt, no dpkg and no package manager of any kind. There is no
curl either: vks-terminal-auth makes the HTTP requests the toolbox needs, and curl would add 26
packages. VKS Terminal defines two slices itself (`image/os/slices/`), for bash-completion and
dtach, which Canonical's [chisel-releases](https://github.com/canonical/chisel-releases) do not
define.

## The environment

| Variable | Value | For |
| --- | --- | --- |
| `DATASTORE_TYPE` | `kubernetes` | calicoctl, which reads Calico through the Kubernetes API |
| `EDITOR`, `VISUAL` | `vi` (vim-tiny) | `kubectl edit` and the like |
| `KUBECONFIG` | `/home/toolbox/.kube/config` | The CLIs; `vks-terminal-auth setup` writes it |
| `PAGER`, `LESS` | `less`, `-R` (colours shown) | The CLIs that page their output |
| `SSL_CERT_FILE` | `/var/lib/vks-terminal/ca-certificates.crt` | Every Go CLI; `toolbox-start` writes it |
| `VKS_TERMINAL_ENV` | `/opt/vks-terminal/vks-terminal.env` | The pod's settings, which `toolbox-start`, `toolbox-info` and vks-terminal-auth read |
| `VKS_TERMINAL_KUBERNETES` | The image's Kubernetes version, such as `1.36` | `toolbox-info` |

The image runs as user `toolbox` (1000), from `/home/toolbox`. The `Containerfile` labels each
image with its VKS Terminal version (`org.opencontainers.image.version`), its Kubernetes version
(`vks-terminal.kubernetes`), the add-on repository its CLI versions follow (`vks-terminal.catalog`)
and the vks-terminal-auth image its binary came from (`vks-terminal.auth`).
