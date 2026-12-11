# The vks-terminal add-on

A VKS add-on that turns VKS Terminal on for a cluster. The VKS Terminal page offers a terminal only
for clusters that have it, and starts their toolbox pods from the image repository it names. It
can also bind VCF Automation groups to cluster roles in the cluster. It does not ship with VKS: it
is a Carvel package in VKS Terminal's own add-on catalog, which VKS 3.7 and later accept next to
their built-in one.

## Offer the add-on to every vSphere Namespace

A Supervisor administrator does this once per Supervisor. A vSphere Namespace editor cannot: VKS
allows an AddonRepository only in `vmware-system-vks-public` or a Supervisor Service's Kubernetes
namespace.

1. Get `addonrepository.yaml` from a
   [GitHub release](https://github.com/b-team-hq/vks-terminal/releases), or make it for your own
   registry:

   ```bash
   make supervisor DOMAIN=example.com PULL=registry.example.com   # makes dist/addonrepository.yaml
   ```

2. With the Supervisor as kubectl's context, apply it:

   ```bash
   kubectl apply -f addonrepository.yaml
   ```

3. Check that VKS lists the add-on's versions, as AddonReleases `vks-terminal.<domain>.<version>`:

   ```bash
   kubectl get addonreleases -A | grep vks-terminal
   ```

This registers the catalog's tag `stable`. Each release moves the tag, and VKS lists the new
version within about ten minutes, with nothing to apply on the Supervisor. A cluster that has the
add-on keeps its version until it is [moved](#move-a-cluster-to-a-new-version).

## Turn it on for a cluster

Whoever manages the cluster does this, in the cluster's vSphere Namespace; a vSphere Namespace
editor may.

1. In [`vsphere-namespace/addoninstall.yaml`](vsphere-namespace/addoninstall.yaml), set the
   vSphere Namespace. Apply it, once per vSphere Namespace:

   ```bash
   kubectl apply -f vsphere-namespace/addoninstall.yaml
   ```

2. Label the cluster:

   ```bash
   kubectl label cluster my-cluster -n my-namespace vks-terminal=enabled
   ```

3. Check that ClusterAddon `my-cluster-vks-terminal` turns Ready:

   ```bash
   kubectl get clusteraddon my-cluster-vks-terminal -n my-namespace
   ```

   The VKS Terminal page now says *installed* for the cluster and offers a terminal.

## Move a cluster to a new version

A cluster that has the add-on stays on its version when VKS lists a newer one, until the cluster's
next Kubernetes upgrade. To move it now, in the cluster's vSphere Namespace:

1. Pin the AddonInstall to the new version's AddonRelease (`kubectl get addonreleases -A | grep
   vks-terminal` lists them). This moves every labelled cluster in the vSphere Namespace:

   ```bash
   kubectl patch addoninstall vks-terminal -n my-namespace --type=merge -p \
     '{"spec":{"releaseFilter":{"ref":{"name":"vks-terminal.example.com.1.2.3","namespace":"vmware-system-vks-public"}}}}'
   ```

2. Check that the cluster's ConfigMap has the new version:

   ```bash
   kubectl get configmap my-cluster-vks-terminal -n my-namespace -o jsonpath='{.data.addonVersion}'
   ```

3. Remove the pin, so that clusters move again at their Kubernetes upgrades:

   ```bash
   kubectl patch addoninstall vks-terminal -n my-namespace --type=json \
     -p '[{"op":"remove","path":"/spec/releaseFilter"}]'
   ```

## Give groups rights in a cluster

Users act in a cluster with the rights its RBAC gives their VCF Automation groups. VCF
Automation's `edit-<id>-<project>@<id>.net` group is cluster-admin in its VKS clusters already;
bind other groups here.

1. In [`vsphere-namespace/addonconfig.yaml`](vsphere-namespace/addonconfig.yaml), set the
   vSphere Namespace, the cluster, and a `{group, clusterRole}` pair per binding. `kubectl auth
   whoami` in a toolbox shows the user's groups as the cluster sees them.
2. Apply it, before or after the label:

   ```bash
   kubectl apply -f vsphere-namespace/addonconfig.yaml
   ```

3. Check, in the cluster (a toolbox's `portal:<cluster>` context), that the bindings are there:

   ```bash
   kubectl get clusterrolebindings | grep vks-terminal:
   ```

Removing a binding from the AddonConfig removes its ClusterRoleBinding within seconds.

## Turn it off for a cluster

```bash
kubectl label cluster my-cluster -n my-namespace vks-terminal-
```

The AddonInstall takes the add-on off a cluster that loses the label, and the page stops offering
a terminal there. The example AddonConfig goes with it (its `owned-for-deletion` annotation).
Deleting the AddonInstall turns the add-on off for every cluster in the vSphere Namespace.

## Release it by hand

A [VKS Terminal release](../README.md#release-a-version) does this from GitHub Actions. By hand, it
needs make, gzip, base64 and the [Carvel](https://carvel.dev) tools ytt, kctrl, kbld and imgpkg.

1. Raise [`../VERSION`](../VERSION).
2. Add this version to the catalog:

   ```bash
   make release DOMAIN=example.com PULL=registry.example.com [PUSH=127.0.0.1:5000] [FIRST=yes]
   ```

   | Variable | Meaning |
   | --- | --- |
   | `DOMAIN` | A DNS domain of yours: the package is `vks-terminal.<DOMAIN>`. It cannot change once a catalog is published. |
   | `FIRST` | `yes` for the first release only, which starts the catalog. Refused once the catalog exists. |
   | `PULL` | The registry as the Supervisor and the clusters reach it. The toolbox images must be there as `vks-terminal/vks-terminal:<Kubernetes minor>-<version>`. |
   | `PUSH` | The registry to push to, if not `PULL`. Plain HTTP works for `127.0.0.1`. |

3. Check that the catalog has the version: `imgpkg tag list -i registry.example.com/vks-terminal/catalog`
   lists `<version>` and `stable`.

`make render` renders this version into `dist/package` without a registry.

## How the catalog works

Every release adds one version to the catalog, the imgpkg bundle `vks-terminal/catalog`, and pushes
it as tags `<version>` and `stable`. The catalog lives in the registry alone, and only grows: a
released version's Package carries its AddonConfigDefinition and clusters may be using it, so it is
never rendered again. A release pulls `stable` and stops if it cannot, so a registry hiccup cannot
replace the catalog with one holding only the new version. If `stable` is ever lost or damaged, the
newest `<version>` tag holds the same catalog.

## Values

| Value | Default | Meaning |
| --- | --- | --- |
| `rbac.bindings` | `[]` | `{group, clusterRole}` pairs: a VCF Automation group as the cluster sees it, and a ClusterRole such as `view`, `edit`, `admin` or `cluster-admin`. |
| `toolbox.imageRepository` | The registry the release was built for: `<PULL>/vks-terminal/vks-terminal` | The toolbox images ([../image](../image/README.md)) |

From them, VKS makes:

| Where | What |
| --- | --- |
| The cluster's vSphere Namespace | ConfigMap `<cluster>-vks-terminal`, with `imageRepository` and `addonVersion`: the switch the page reads, as the signed-in user |
| The cluster | One ClusterRoleBinding per binding, named `vks-terminal:<cluster role>:<group>`. Without bindings, nothing. |

## Files

| Folder | What it holds | Who uses it |
| --- | --- | --- |
| [`build/`](build/) | The build's inputs, its helper and kctrl's push settings | The build |
| [`cluster/`](cluster/) | The ytt templates kapp-controller renders in the cluster, inline in the Package | The build |
| `Makefile` | The build; the version it releases is VKS Terminal's, [`../VERSION`](../VERSION) | Whoever releases |
| [`package/`](package/) | One version's Package, PackageMetadata and AddonConfigDefinition (the values' schema and what VKS makes from them) | The build |
| [`supervisor/`](supervisor/addonrepository.yaml) | The registration of the catalog, applied once | A Supervisor administrator |
| [`vsphere-namespace/`](vsphere-namespace/) | The AddonInstall that turns it on, and an example AddonConfig | Whoever manages the cluster |

## Status

Tested with VCF 9.1.2 and VKS 3.8.1:

- **The catalog** (0.7.0): the release's `addonrepository.yaml`, applied once, registered the tag
  `stable`, and VKS listed the version.
- **On and off** (0.7.0): labelled, the cluster's ClusterAddon turned Ready and its ConfigMap named
  the release's image repository. With the label removed, the ClusterAddon was removed, and the
  AddonConfig with it (`owned-for-deletion`).
- **Bindings** (before the first release, with an AddonConfig): a group bound to `view` got its
  ClusterRoleBinding, and the cluster's vSphere Namespace had the ConfigMap, readable by a tenant
  user. With the bindings set to `[]`, the ClusterRoleBinding was gone within seconds and the add-on
  stayed Ready.
- **A new version** (0.7.0 to 0.8.0): VKS listed 0.8.0 279 s after the release moved `stable`, with
  nothing applied. A cluster on 0.7.0 stayed there (`UpgradePending` False) until its AddonInstall
  was pinned to 0.8.0, as the Supervisor administrator. It then moved within seconds, and stayed on
  0.8.0 once the pin was removed.

Not tested yet: a cluster moving at a Kubernetes upgrade, and a binding for a group a real user is
in.
