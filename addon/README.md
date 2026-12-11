# The vks-terminal add-on

A VKS add-on that turns VKS Terminal on for a cluster. The VKS Terminal page offers a terminal only
for clusters that have it, and starts their toolbox pods from the image repository it names. It
can also bind VCF Automation groups to cluster roles in the cluster. Apache 2.0 (`../LICENSE`).

It is ours, not Broadcom's: a Carvel package in our own add-on repository, which VKS 3.7 accepts
next to its built-in one.

## What it does on a cluster

From the cluster's AddonConfig (`<cluster>-vks-terminal`, optional), VKS makes:

- **In the cluster's vSphere Namespace:** ConfigMap `<cluster>-vks-terminal`, with `imageRepository`
  and `addonVersion`. This is the switch the page reads, as the signed-in user.
- **In the cluster:** one ClusterRoleBinding per entry of `rbac.bindings`, named
  `vks-terminal:<cluster role>:<group>`. Without bindings it deploys nothing in the cluster.

| Value | Default | Meaning |
| --- | --- | --- |
| `toolbox.imageRepository` | the registry the release was built for, `…/vks-terminal/vks-terminal` | The toolbox images, one tag per Kubernetes minor version and VKS Terminal version ([../image](../image/README.md)). |
| `rbac.bindings` | `[]` | `{group, clusterRole}` pairs: a VCF Automation group as the cluster sees it (`kubectl auth whoami` in a toolbox shows the user's groups), and a ClusterRole such as `view`, `edit`, `admin` or `cluster-admin`. |

VCF Automation's `edit-<id>-<project>@<id>.net` group is cluster-admin in its VKS clusters
already; bindings are for other groups.

## What is where

| Folder | What it holds | Who uses it |
| --- | --- | --- |
| [`supervisor/`](supervisor/addonrepository.yaml) | The registration of the add-on's catalog, applied once | A Supervisor administrator |
| [`vsphere-namespace/`](vsphere-namespace/) | The AddonInstall that turns it on, and an example AddonConfig | Whoever manages the cluster |
| [`package/`](package/) | One version's Package, PackageMetadata and AddonConfigDefinition (the values' schema and what VKS makes from them) | The build |
| [`cluster/`](cluster/) | The ytt templates kapp-controller renders in the cluster, inline in the Package | The build |
| [`build/`](build/) | The build's inputs, its helper and kctrl's push settings | The build |
| `Makefile` | The build; the version it releases is VKS Terminal's, [`../VERSION`](../VERSION) | Whoever releases |

## Turn it on

**1. Offer it to every vSphere Namespace: a Supervisor administrator, once.**

```bash
make supervisor DOMAIN=example.com PULL=registry.example.com
kubectl apply -f dist/addonrepository.yaml
```

That registers the catalog's tag `stable` in `vmware-system-vks-public`, and VKS lists every
version in the catalog (AddonRelease `vks-terminal.<domain>.<version>`). Releases move the tag and
VKS picks up a new version within about ten minutes, so nobody applies anything per release. A
vSphere Namespace editor cannot do this step: VKS allows an AddonRepository only in
`vmware-system-vks-public` or a Supervisor Service's Kubernetes namespace.

**2. Turn it on for a cluster: whoever manages the cluster** (a vSphere Namespace editor may), in
the cluster's vSphere Namespace. Set the vSphere Namespace (and, for the AddonConfig, the cluster
and the values) in the files of [`vsphere-namespace/`](vsphere-namespace/), then:

```bash
kubectl apply -f vsphere-namespace/addoninstall.yaml
kubectl label cluster my-cluster vks-terminal=enabled
kubectl apply -f vsphere-namespace/addonconfig.yaml    # optional, before or after the label
```

`ClusterAddon my-cluster-vks-terminal` turns Ready when the add-on is on the cluster. Removing the
label (or the AddonInstall) takes it off again, and the page stops offering a terminal there.

## Release

Every release adds one version to a catalog, the imgpkg bundle `vks-terminal/catalog`.
The catalog only grows: a released version's Package is never rendered again, because it carries
its AddonConfigDefinition and clusters may be using it. Tag `stable` is the latest catalog, and tag
`<version>` the catalog as that version was released. The catalog lives in the registry alone.

It needs make, gzip, base64 and the [Carvel](https://carvel.dev) tools ytt, kctrl, kbld and imgpkg
(kctrl runs the last two). With a new `../VERSION` (a release from GitHub Actions does this for
you, [../README.md](../README.md#releases)):

```bash
make release DOMAIN=example.com PULL=registry.example.com PUSH=127.0.0.1:5000
```

- `DOMAIN` is a DNS domain of yours: the package is `vks-terminal.<DOMAIN>`.
- `PULL` is the registry as the Supervisor and the clusters reach it. The toolbox images are
  expected there as `vks-terminal/vks-terminal:<Kubernetes minor>-<version>`.
- `PUSH` is the registry to push to, if not `PULL` (plain HTTP works for `127.0.0.1`).

The release renders this version into `dist/package` (`make render` stops there), pulls the
catalog from `PUSH`, stops if `VERSION` is in it already, adds this version and pushes the catalog
as `<version>` and as `stable`; the Makefile describes each step. The first release starts the
catalog with `FIRST=yes` instead, which is refused once `stable` exists. Without it, a release that
cannot pull `stable` stops, so a registry hiccup cannot replace the catalog with one holding only
the new version. If `stable` is ever lost or damaged, the newest `<version>` tag holds the same
catalog.

## Status

The AddonConfigDefinition and the cluster templates are those of 0.1.1, tested with VKS 3.8.1.
Turned on for a cluster with a test binding (a group to `view`), the ClusterAddon turned Ready, the
ConfigMap appeared in the cluster's vSphere Namespace (readable by a tenant user), and the
ClusterRoleBinding was there. With the AddonConfig's bindings set to `[]`, the ClusterRoleBinding was
gone within seconds and the add-on stayed Ready with its ConfigMap.

Not tested on a Supervisor yet: the catalog (0.2.0 is its first release), with the templates inline
in the Package and one registration on the tag `stable`; VKS picking up a moved tag; a cluster
moving from one version to the next; the AddonConfig's `owned-for-deletion` annotation; a binding
for a group a real user is in; and taking the add-on off a cluster.
