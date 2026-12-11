# VKS Terminal

A terminal for VKS clusters in the VCF Automation tenant portal. A user opens **VKS Terminal**,
picks a cluster, and gets a shell with kubectl, helm, k9s and the cluster's other CLIs. The tools
act as the signed-in user, through the portal session: no API token and no administrator
kubeconfig. © Broadcom, under the Apache License 2.0 ([LICENSE](LICENSE), [NOTICE](NOTICE)).

![Opening VKS Terminal from the tenant portal, then kubectl auth whoami showing the signed-in
user, k9s, and kubectl get nodes](docs/images/vks-terminal.gif)

## Quickstart

Two commands, by two administrators, and VKS Terminal is on for every VKS cluster. Nothing is
built, and nothing is done per vSphere Namespace or per cluster. It suits an environment where:

- VCF is 9.1.2 or later, and the Supervisor runs VKS 3.7 or later, which accepts add-on catalogs
  other than its own.
- A vSphere administrator may accept a Supervisor Service that is not signed (below).
- The Supervisor and the VKS clusters can pull from `ghcr.io`, where the add-on's catalog and the
  toolbox images are.
- Toolbox pods reach VCF Automation at the address browsers use.

Otherwise, see [Other ways to set it up](#other-ways-to-set-it-up).

> **One way per Supervisor.** A Supervisor gets the add-on either from the quickstart's Supervisor
> Service, for every cluster, or from the [per-vSphere-Namespace install](#other-ways-to-set-it-up),
> never both. With both, VKS marks each cluster that both select as a conflict, and neither way
> alone sets the cluster's version or takes the add-on off it. `install-addon` looks at the
> Supervisor before it changes anything, and stops, changing nothing, if the Supervisor has the
> other way. `install-addon --status` shows which way a Supervisor has;
> [Switch ways](#switch-ways) says how to change it.

1. A vSphere administrator, such as administrator@vsphere.local:

   ```bash
   curl -fsSL https://github.com/b-team-hq/vks-terminal/releases/latest/download/install-addon | bash
   ```

   It asks for vCenter's address, the user and the password, downloads the release's Supervisor
   Service, adds it to vCenter's Supervisor Services and installs it on the Supervisor. The service
   registers the add-on's catalog and turns the add-on on for every VKS cluster, in every vSphere
   Namespace, now and later. A cluster labelled `vks-terminal=disabled` is left out:

   ```bash
   kubectl label cluster my-cluster -n my-namespace vks-terminal=disabled
   ```

   The service is not signed, so vCenter installs it only once it is accepted as unverified, as
   the vSphere Client also asks; the script asks before it changes anything. The service holds no
   container images: only the registration and one AddonInstall. If this machine does not trust
   vCenter's certificate, the script shows the root CA from vCenter's own CA list (vCenter's VMCA,
   unless it was replaced), with its fingerprint, and asks whether to trust it. With more than one
   Supervisor, it asks which; run it once for each.

   Every cluster runs the service's version. Running the command again after a later release
   upgrades the service, and every cluster moves to that version.

2. A provider administrator, with a
   [provider API token](portal/README.md#before-you-start):

   ```bash
   curl -fsSL https://github.com/b-team-hq/vks-terminal/releases/latest/download/install-plugin | bash
   ```

   It asks for VCF Automation's address, the token, and which organizations to publish to: press
   Enter for every one. It downloads the release's plugin, installs it and publishes it. If this
   machine does not trust VCF Automation's certificate (VCF signs it with vCenter's VMCA unless it
   was replaced), the script shows the root CA that VCF Automation sends, with its fingerprint, and
   asks whether to trust it. Toolbox pods then trust it too.

3. Users reload the tenant portal and [open a terminal](#open-a-terminal).

To read a script before it runs, download it and run it with `bash install-addon` or
`bash install-plugin`. Options answer the questions in advance, for scripts: such as
`bash -s -- --vcenter vcenter.example.com --every-cluster` after the pipe. `--help` lists them.

## Other ways to set it up

Instead of the quickstart's Supervisor Service, a Supervisor can have the per-vSphere-Namespace
install: the add-on's catalog is registered, and each vSphere Namespace turns the add-on on for its
clusters labelled `vks-terminal=enabled`. It suits an environment that wants the add-on only on
chosen clusters, or does not accept an unsigned Supervisor Service. Some environments need other
parts changed too: the catalog and images in their own registry, the plugin for some organizations
only, or a CA given as a file. The parts come from a
[GitHub release](https://github.com/b-team-hq/vks-terminal/releases): use the parts of one version
together.

| Step | Who | What | How |
| --- | --- | --- | --- |
| 1 | A vSphere administrator, once per Supervisor | Offer the add-on to every vSphere Namespace | `install-addon --per-namespace`, or [by hand](addon/README.md#offer-the-add-on-to-every-vsphere-namespace) |
| 2 | A provider administrator | Install the portal plugin | [Install the plugin](portal/README.md#install-the-plugin) |
| 3 | Whoever manages a cluster, once per cluster | Turn the add-on on for the cluster | [Turn it on for a cluster](addon/README.md#turn-it-on-for-a-cluster) |

The same one-way rule holds: `install-addon --per-namespace` stops, changing nothing, on a
Supervisor that has the quickstart's Supervisor Service. Applying the files by hand checks nothing,
so run `install-addon --status` first.

The toolbox images are published with each release, so nobody builds them to set up. The
Supervisor and the clusters need to reach the registry they are in.

### Switch ways

To move a Supervisor from one way to the other, take the one it has off first:

```bash
curl -fsSL https://github.com/b-team-hq/vks-terminal/releases/latest/download/install-addon | bash -s -- --remove
```

It lists what it will delete and asks. Taking the Supervisor Service off takes the add-on off every
cluster; taking the per-vSphere-Namespace install off deletes the registration and every vSphere
Namespace's AddonInstall for the add-on. Clusters have no add-on until the other way is installed.
Toolbox pods and the plugin are not touched, but a terminal works again only once the cluster has
the add-on.

## Open a terminal

1. In the tenant portal, open **VKS Terminal**, at the top of Build & Deploy > Services.
2. Find the cluster. Its **vks-terminal add-on** column must say *installed*. If it does not, the
   cluster may be new (VKS adds the add-on within minutes), labelled `vks-terminal=disabled`, or on
   a Supervisor with the [per-vSphere-Namespace install](#other-ways-to-set-it-up), where whoever
   manages the cluster [turns it on](addon/README.md#turn-it-on-for-a-cluster).
3. Click **Open terminal**. The first time, the page creates your toolbox pod, which takes a few
   seconds.
4. Check that you are yourself in the cluster:

   ```bash
   kubectl auth whoami
   ```

kubectl's current context, `portal:<cluster>`, is the cluster; `portal:<vSphere Namespace>` is its
vSphere Namespace. Both work while the terminal is connected and for up to an hour after.
`toolbox-info` lists every tool and its version (`toolbox-info -o json` for scripts). Leaving the
page keeps your shell running: open the terminal again to return to it.

## Versions

VKS Terminal has one version, in [VERSION](VERSION). Every part carries it: the portal plugin, the
add-on, the toolbox images and the vks-terminal-auth inside them. The plugin asks for the images of
its own version: plugin 0.7.0 runs `vks-terminal:<Kubernetes minor>-0.7.0`, such as
`vks-terminal:1.36-0.7.0`, from the repository the cluster's add-on names. What the plugin and an
image expect of each other can change between versions ([the contract](docs/architecture.md#what-the-page-and-the-image-expect-of-each-other));
within one version it never does.

`portal/package.json`, `portal/package-lock.json` and `portal/public/manifest.json` repeat the
version, and the portal's build refuses to run if they differ from `VERSION`.

## Release a version

A release is one tag, `v<version>`, on a commit in `main`. GitHub Actions builds, tests and
publishes every part to `ghcr.io/<owner>/vks-terminal/`, and makes the GitHub release last. A
version is released once.

1. In a pull request, raise the version, with `version` set to it (such as `version=1.2.3`):

   ```bash
   echo "$version" > VERSION
   (cd portal && npm version --no-git-tag-version "$version")   # package.json and package-lock.json
   ```

   and set `"version"` in `portal/public/manifest.json` to the same.
2. Merge it once **CI result** is green.
3. Tag `main` and push the tag:

   ```bash
   git fetch origin
   git tag "v$version" origin/main
   git push origin "v$version"
   ```

4. Watch the **Release** workflow. In order, it publishes:

   | Step | What |
   | --- | --- |
   | 1 | `vks-terminal-auth:<version>`, checked and built |
   | 2 | The toolbox images `vks-terminal:<minor>-<version>`, each built with that vks-terminal-auth (by digest) and tested |
   | 3 | The add-on, into the catalog, once every image has passed and the plugin has built |
   | 4 | The GitHub release: the plugin zip, `install-plugin` and `install-addon` (each set to download that release's files), `supervisor-service.yaml`, `addonrepository.yaml`, vks-terminal-auth's archive and `SHA256SUMS` |

   If a run fails for a reason outside the code, such as a registry outage, run it again with
   **Re-run failed jobs**. A fault in the code needs a new version: fix it, and release the next.

## Change a part

Each part builds and tests on its own; its README says how. CI builds and tests the parts a pull
request changes; merge once **CI result** is green.

| Part | What it is | Build | Test |
| --- | --- | --- | --- |
| [addon/](addon/README.md) | The vks-terminal VKS add-on, which turns VKS Terminal on for a cluster | `make render DOMAIN=… PULL=…` | CI releases it into a throwaway registry |
| [auth/](auth/README.md) | vks-terminal-auth, which gives kubectl the user's identity | `make` | `make check` |
| [image/](image/README.md) | The toolbox images, one per Kubernetes minor version | `make` | `make test` |
| [portal/](portal/README.md) | The VKS Terminal page, a VCF Automation portal plugin | `npm ci && npm run build` | Install it on a test VCF |

## Learn more

| Page | What it explains |
| --- | --- |
| [docs/architecture.md](docs/architecture.md) | How a terminal works, from the click to a shell that acts as the user |
| [docs/security.md](docs/security.md) | What VKS Terminal trusts and holds, and what it does not protect against |
| [docs/toolbox.md](docs/toolbox.md) | The tools in a toolbox, their versions, and why there is no vcf CLI |
