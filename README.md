# VKS Terminal

A terminal for VKS clusters in the VCF Automation tenant portal. A user picks a cluster on the
VKS Terminal page, and the page opens a shell in the user's toolbox pod next to that cluster, with
kubectl, helm, k9s and the cluster's other CLIs. They act as the signed-in user, through the
portal session: no API token and no administrator kubeconfig. Apache 2.0 ([LICENSE](LICENSE)).

## Parts

| Folder | What it is |
| --- | --- |
| [portal/](portal/README.md) | The VKS Terminal page, a VCF Automation portal plugin. It lists the user's clusters, creates the user's toolbox pod as that user and opens the shell in the browser. |
| [image/](image/README.md) | The toolbox images, one per Kubernetes minor version, with every CLI built in. |
| [addon/](addon/README.md) | The vks-terminal VKS add-on. It turns VKS Terminal on for a cluster, names the image repository, and can bind VCF Automation groups to cluster roles. |
| [auth/](auth/README.md) | vks-terminal-auth, in every image. It gives kubectl the user's identity from the portal session. |

Each folder builds on its own; its README says how.

## Versions

VKS Terminal has one version, in [VERSION](VERSION), and the portal plugin, the toolbox images and
the add-on all carry it. **Install the parts of one version together.** The plugin asks for the
images of its own version: plugin 0.6.0 runs `vks-terminal:<Kubernetes minor>-0.6.0`, such as
`vks-terminal:1.36-0.6.0`, from the repository the cluster's add-on names. What the plugin and an
image expect of each other (the pod's settings file, mounts and start messages, the shell command)
can change between versions; within one version it never does.

`portal/package.json`, `portal/package-lock.json` and `portal/public/manifest.json` repeat the
version, and the portal's build refuses to run if they differ from `VERSION`. vks-terminal-auth is
the exception: users never install it, the images carry it, so it has its own version
(`auth/VERSION`), and `image/auth.lock` names the release the images are built with.

## Releases

CI (`.github/workflows/ci.yml`) builds and tests the parts a pull request or a push to `main`
changes. A release is a tag pushed on a commit in `main`; its workflow checks the tag against the
version, builds, tests and publishes to `ghcr.io/<owner>/vks-terminal/`, and makes a GitHub release
last. A version that has a GitHub release is never released again: raise it.

| Tag | Publishes |
| --- | --- |
| `v<VERSION>` | VKS Terminal (`release.yml`): the toolbox images `vks-terminal:<minor>-<version>`, built with the vks-terminal-auth that `image/auth.lock` names and tested, one per Kubernetes minor version; then this version in the add-on catalog `catalog` (tags `<version>` and `stable`; package `vks-terminal.b-team-hq.github.io`); then a GitHub release with the plugin zip, `addonrepository.yaml` and `SHA256SUMS`. The add-on goes into the catalog only once every image has passed and the plugin has built. |
| `auth/v<auth/VERSION>` | vks-terminal-auth (`release-auth.yml`): the image `vks-terminal-auth:<version>`, the archive and `SHA256SUMS`, and branch `auth-lock/<version>`, which points `image/auth.lock` at the new image: open a pull request from it. |

A new vks-terminal-auth reaches users in three steps: tag `auth/v…`, merge the `auth-lock/…` pull
request, then raise `VERSION` and tag `v…`.

## Tools in a pod made by the VKS Terminal page

The toolbox pod has no `vcf` CLI: the portal session gives kubectl the user's identity, which was
the `vcf` CLI's main job there. Of the `vcf` CLI's 13 public plugins (VCF CLI 9.1.2), three are
upstream CLIs packaged for it. The toolbox image carries those upstream CLIs instead, pinned by
checksum when it is built:

| Upstream CLI | In place of | Notes |
| --- | --- | --- |
| `argocd` | `vcf argocd` | Argo CD's own CLI, which the plugin embeds; the plugin's own `instance` command has no counterpart. Logs in to an Argo CD server, or works through kubectl's context with `--core`. |
| `imgpkg` | `vcf imgpkg` | Carvel imgpkg. |
| `kctrl` | `vcf package` (deprecated in favor of `vcf addon`) | Carvel kapp-controller's CLI, whose `package` commands the plugin offers. Uses kubectl's context, so it acts as the user. |

The other ten (addon, cluster, kubernetes-release, mirror, namespaces, pais, registry-secret,
secret, telemetry, vm) are VMware's own, with no upstream CLI behind them, and have no
replacement in the pod: use the portal, or kubectl on the objects in
`portal:<vSphere Namespace>`. None of the plugins downloads another CLI when it runs; the
download addresses in them belong to libraries they embed. The image also has the CLIs for VKS's
add-ons (istioctl, velero, cilium, hubble, cmctl) and antctl and calicoctl for the cluster's
Kubernetes version ([image/README.md](image/README.md)).
