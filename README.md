# VKS Terminal

A terminal for VKS clusters in the VCF Automation tenant portal. A user opens **VKS Terminal**,
picks a cluster, and gets a shell with kubectl, helm, k9s and the cluster's other CLIs. The tools
act as the signed-in user, through the portal session: no API token and no administrator
kubeconfig. © Broadcom, under the Apache License 2.0 ([LICENSE](LICENSE), [NOTICE](NOTICE)).

![Opening VKS Terminal from the tenant portal, then kubectl auth whoami showing the signed-in
user, k9s, and kubectl get nodes](docs/images/vks-terminal.gif)

## Set it up

Three steps, in this order. The parts come from a
[GitHub release](https://github.com/b-team-hq/vks-terminal/releases): use the parts of one version
together.

| Step | Who | What | How |
| --- | --- | --- | --- |
| 1 | A Supervisor administrator, once per Supervisor | Offer the add-on to every vSphere Namespace | [Offer the add-on](addon/README.md#offer-the-add-on-to-every-vsphere-namespace) |
| 2 | A provider administrator | Install the portal plugin | [Install the plugin](portal/README.md#install-the-plugin) |
| 3 | Whoever manages a cluster, once per cluster | Turn the add-on on for the cluster | [Turn it on for a cluster](addon/README.md#turn-it-on-for-a-cluster) |

The toolbox images are published with each release, so nobody builds them to set up. The
Supervisor and the clusters need to reach the registry they are in.

## Open a terminal

1. In the tenant portal, open **VKS Terminal**, at the top of Build & Deploy > Services.
2. Find the cluster. Its **vks-terminal add-on** column must say *installed*; if it does not, ask
   whoever manages the cluster to [turn it on](addon/README.md#turn-it-on-for-a-cluster).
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
   | 4 | The GitHub release: the plugin zip, `addonrepository.yaml`, vks-terminal-auth's archive and `SHA256SUMS` |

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
