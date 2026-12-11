# VKS Terminal: a VCF Automation portal plugin

A **VKS Terminal** page in the VCF Automation tenant portal. It lists the VKS clusters in the
signed-in user's vSphere Namespaces and opens a shell in the browser for any of them, with
`kubectl`, `helm`, `k9s`, `argocd`, `imgpkg`, `kctrl` and the CLIs for VKS's add-ons
([../image](../image/README.md)). kubectl, helm, k9s and kctrl work on the cluster at once, as
the signed-in user, with that user's rights, through the user's portal session (context
`portal:<cluster>`). Context `portal:<vSphere Namespace>` is the cluster's vSphere Namespace.
Both work while the terminal is connected and for up to an hour after. There is no `vcf` CLI and
no API token to create: argocd, imgpkg and kctrl are the upstream CLIs that three of its plugins
carry ([../README.md](../README.md#tools-in-a-pod-made-by-the-vks-terminal-page)).

The shell runs in the user's toolbox pod for the cluster, a vSphere Pod. The first time a user
opens a cluster's terminal, the plugin creates the pod and its ConfigMap in the cluster's vSphere
Namespace, **as that user**, from the toolbox image for the cluster's Kubernetes version; it is
ready in seconds. Later opens connect at once. The pod belongs to the cluster: deleting the
cluster deletes it.

Since 0.5.0 a cluster has a terminal only when it has the **vks-terminal add-on**
([../addon](../addon/README.md)), which whoever manages the cluster installs. The add-on names the
toolbox images' repository; the page lists it per cluster and offers no terminal without it.

## What you need

- **VCF Automation 9.1.1 or later.** The plugin is Angular 21 with manifest version 7.0.0.
  Tested on 9.1.2, in an All Apps organization.
- **VKS clusters in vSphere Namespaces with a default pod network**, with the vks-terminal
  add-on ([../addon](../addon/README.md)), and the toolbox images in a registry the Supervisor
  can pull from ([../image](../image/README.md)). The toolbox pod needs no reservations: its 2
  CPUs, 2 GiB of memory and 4 GiB of disk are limits, with zero CPU and memory requests (a
  vSphere Pod's requests become vSphere reservations).
- **Users who may create pods and ConfigMaps, exec into pods and read Secrets** in their
  vSphere Namespace (Secrets: the cluster's API server address and CA). These rights are part
  of the user's own role; the plugin adds none. In the cluster, users get what its RBAC gives
  their VCF Automation groups.
- **To build:** Node.js 22.14 or later and npm (Linux, macOS or Windows).
- **To install:** a provider administrator's API token, and curl, jq, unzip and zip.

## Build

```bash
npm ci                # once, and whenever package-lock.json changes
npm run build         # makes dist/vks-terminal-<version>.zip
npm run format        # after changing the code: lays it out with Prettier
```

`npm ci` installs the packages at the versions pinned in `package-lock.json`, without running
their install scripts, and refuses a Node.js older than 22.14 (`.npmrc`). `npm run build` runs
`ng build`, then `zip.mjs`, which zips the build with the repository's `LICENSE` (and checks that
`package.json`, `package-lock.json` and `public/manifest.json` give VKS Terminal's version,
`../VERSION`). The zip holds no environment
settings, so one build serves every VCF environment. `npm run format` formats the code in `src/`,
`zip.mjs` and `webpack.config.js` at 100 characters a line (`.prettierrc.json`); it leaves the
components' inline templates as written.

## Install

As a provider administrator:

```bash
./install-plugin --vcfa https://vcfa.example.com --org my-org \
  --ca my-ca.pem dist/vks-terminal-<version>.zip
```

This adds the environment's settings to the plugin (`assets/config.json`) and uploads it
through VCF Automation's provider API (`/cloudapi/extensions/ui`). It then publishes the plugin
to the organizations given with `--org` (or `--all-orgs`). It replaces an installed VKS
Terminal; `--remove` deletes it. Users see **VKS Terminal** in the portal's navigation after a
reload. The settings:

- `--ca FILE`: your CA, if VCF Automation's certificate is not signed by a public CA. The script
  trusts it, and toolbox pods install it; a vSphere Namespace's `kube-root-ca.crt` does not cover
  it. (The cluster's own CA comes from the cluster's kubeconfig Secret.)
- `--pod-vcfa URL`: the VCF Automation address for toolbox pods, if pods reach it at another
  name than browsers do.

`./install-plugin --help` lists every option. Settings are read when a toolbox pod is created.
After you change them, users pick them up with Recreate toolbox. The toolbox image is not a
plugin setting: it comes from each cluster's add-on.

## Security

- **The user's identity only.** Every API call carries the signed-in user's own portal token,
  and the terminal uses the user's portal session cookie. The plugin stores no credential of
  its own and can do only what the user's role allows. It does give the user's own session
  token to the user's own toolbox pod (see the next point).
- **A pod per user, not a boundary.** Each user gets their own toolbox pod per cluster, so
  files and shell history are not shared by accident. VCF has no per-pod permission to run
  commands in pods: anyone who may exec into pods in the vSphere Namespace can still reach
  another user's pod (with kubectl) and what it holds: the user's portal session token, which
  the pod holds from when the user connects until an hour at most after they leave. That token
  can do whatever the user can anywhere in VCF Automation, not only in this vSphere Namespace.
  The pod also holds a cluster certificate in the user's name, ten minutes at most. Since 0.3.8
  a pod holds no administrator kubeconfig, so commands in the cluster run as the pod's user and
  the cluster's audit log names them. Pods made by VKS Terminal 0.3.7 and older still mount the
  administrator kubeconfig Secret until they are recreated.
- **Nothing secret in the plugin.** `assets/config.json` holds the CA certificate and, if
  given, VCF Automation's address for pods. The plugin's files are served only to signed-in users
  of the organizations it is published to.
- **What runs in the pod** is the toolbox image ([../image](../image/README.md)), whose CLIs are
  pinned by checksum when it is built; nothing is downloaded when the pod starts. The page passes
  the pod only its settings and CAs. Since 0.5.0 the plugin and the toolbox are under the Apache
  License 2.0 (`LICENSE` in the zip).
- **Third-party code:** xterm.js and its fit and Unicode 11 addons (MIT) are bundled;
  `3rdpartylicenses.txt` in the zip lists every bundled package. Since 0.5.2 the menu icon,
  `assets/terminal.svg`, is Clarity's `terminal` icon (MIT; the notice is in the file). Angular
  and rxjs come from the portal at run time (the zip carries copies only as a fallback).
  Broadcom's plugin API, `@vcfa/container-hooks`, always comes from the portal, so the zip holds
  none of Broadcom's code. Up to 0.4.0 it held a copy of `@vcfa/sdk`, which is under Broadcom's
  licence.

## How it works

- **Lists:** vSphere Namespaces from the CCI API, clusters (`cluster.x-k8s.io`) and toolbox
  pods from each vSphere Namespace's Kubernetes API through VCF Automation's proxy
  (`/proxy/k8s/namespaces/<urn>`).
- **Reads the add-on:** ConfigMap `<cluster>-vks-terminal` in the cluster's vSphere Namespace,
  which VKS makes from the cluster's add-on: its `imageRepository`. The pod's image is that
  repository tagged with the cluster's Kubernetes minor version and the plugin's own version
  (`spec.topology.version` `v1.36.6+vmware.2` and plugin 0.6.0 give `:1.36-0.6.0`): only the image
  of the same version is known to match the pod the plugin makes
  ([../README.md](../README.md#versions)). If there is no image for a version, the pull fails and
  the page says so.
- **Creates on first open:** the signed-in user's own vSphere Pod `<cluster>-toolbox-<user>`
  and a ConfigMap of the same name (the settings, the optional CA, the cluster's API server
  address and CA). `<user>` is the user's VCF Automation name in lower case, with every run of
  other characters than a-z and 0-9 as one `-`; if that changes the name (`jan.k` becomes
  `jan-k`), or the pod name would pass 63 characters, it is shortened to fit and ends in 8 hex
  digits of the name's SHA-256, so two users never share a pod. Clusters whose names pass 46
  characters get no toolbox. The page lists and opens only the user's own pods (annotation
  `vks-terminal/user`). The pod runs as the image's user (1000), without privileges or
  capabilities, on a read-only root filesystem, with three emptyDir volumes
  (`/var/lib/vks-terminal`, `/home/toolbox`, `/tmp`). It waits for `vks-terminal: ready` in the
  pod's log. A pod that has ended (Failed, for example evicted for lack of memory, or Succeeded)
  never runs again, so opening the terminal replaces it. It mounts no administrator kubeconfig
  (0.3.8 and later): the page reads only the cluster's API server address and CA from the
  cluster's kubeconfig Secret, and keeps nothing else of it.
- **Terminal:** xterm.js on Kubernetes' exec websocket (`v4.channel.k8s.io`) through the same
  proxy, with a TTY. The browser's portal session cookie authenticates it. It uses Unicode 11
  character widths (`@xterm/addon-unicode11`), so emoji such as k9s's take the two cells that
  programs in the pod expect, and falls back to the system's emoji font for them.
- **Size set by the command:** in a vSphere Pod the exec protocol's size messages do not work:
  the first is ignored (the shell stays 80x25) and the second stops all further input while the
  connection stays open. So the page sends none. The command that starts the shell sets its rows
  and columns with `stty`, and when the terminal changes size the page connects again at the
  new size (after it has settled for half a second), back to the same shell.
- **A shell per user that outlives the connection:** the page runs `bash -l` under `dtach`,
  named after the signed-in user (`/tmp/vks-terminal/<user>` in the pod). Leaving the page or
  losing the connection leaves the shell running; opening the terminal again returns to it,
  until the user types `exit`. Returning to a shell, the command first ends that shell's
  earlier clients (a dropped connection leaves its exec process running in the pod), then
  attaches one row short and sets the full size half a second later. The size change makes the
  shell, or a full-screen program such as k9s, redraw on the new screen. A toolbox installed
  before `dtach` was added gets a plain `bash -l` instead.
- **Reconnects by itself:** VCF Automation closes an exec connection after about 150 seconds
  without traffic (close code 1001, "Connection Idle Timeout"). The page sends an empty stdin
  frame (no keystroke) every 30 seconds to keep it open, and reconnects up to three times in a
  row when a connection drops anyway (a sleeping laptop, a paused background tab). Keys typed
  while a connection opens are sent once it is open.
- **Keeps the user's session token in the pod:** while the terminal is connected, the page
  gives the pod's `vks-terminal-auth token` ([../auth](../auth/README.md)) the user's portal
  session token on its standard input, once on each connection and again whenever the portal
  has renewed it. Every 30 seconds it checks; a token due to expire within five minutes is first
  renewed through the portal. The pod keeps the token in a file. Context `portal:<vSphere
  Namespace>` reads it, and context `portal:<cluster>` turns it into a ten-minute cluster
  certificate through VCF Automation and the cluster's Pinniped Concierge (`vks-terminal-auth
  credential`). If the pod refuses it, for example a toolbox made by 0.4 or older, a warning
  under the bar says so (Recreate toolbox fixes it); the page tries the same token again after
  five minutes.
- **Buttons:** Reconnect (back to the user's shell; the pod keeps running), Recreate toolbox (a
  new pod with the current settings; its shells and files are lost) and Remove toolbox (the pod
  and its ConfigMap).
- **Menu entry:** the portal puts every plugin's entry at the top of Build & Deploy > Services,
  above its own vSphere Namespace selector (extension point type `navigation:services:vcf` lands
  in the same place). The plugin cannot change the entry's indent: every plugin entry has an icon,
  and the portal's own entries under Services have none. The portal ignores an entry's `icon`
  image (as of VCF Automation 9.1.2) and draws `iconShape`, a Clarity icon shape, or a cube when
  there is none; `iconShapeSrc` names an SVG under `assets/` that the portal registers as that
  shape when it loads the plugin. The plugin ships Clarity's `terminal` outline icon as
  `assets/terminal.svg`, so it matches the portal's other icons and takes the menu's text colour,
  and registers it as shape `vks-terminal`, leaving Clarity's own `terminal` alone (the portal
  registers that only on some of its own pages). `icon` still names the file for portals that
  draw the image.

## Known issues

- **One sign-in per browser.** The terminal's connection is authenticated by the portal's
  `vcloud_jwt` cookie, which every sign-in on the same VCF Automation address replaces. After a
  sign-in to the provider portal (or another organization) in the same browser, VCF Automation
  refuses the terminal (HTTP 404) until the user signs in to this organization again; use a
  separate browser profile for the provider portal.
- **Services menu after a reload.** Reloading the browser on this page leaves Build & Deploy >
  Services with only the vSphere Namespace selector and Overview. The portal lists a vSphere
  Namespace's services (Virtual Machine, Kubernetes, ...) only after one of its own vSphere
  Namespace pages has loaded them: a route guard on those pages does it, and a plugin's route has
  none. Opening Overview, or choosing a vSphere Namespace in the selector, brings them back. This
  is the portal's behaviour (VCF Automation 9.1.2, read from its scripts); the plugin has no
  supported way to load them.

## Files

From the outside in:

- `public/manifest.json`: the plugin's manifest (extension point `navigation:primary`), and
  `public/assets/terminal.svg`, its menu icon.
- `src/plugin.ts`: what the portal loads (`"exposes": "Navigation"` in the manifest): the page's
  component and its one route. `src/main.ts` and `src/index.html` are unused, but Angular's
  builder needs them.
- `src/app/shell.component.ts`, `home.component.ts`: the page's frame, holding the cluster list
  or the terminal.
- `src/app/cluster-list.component.ts`: the cluster list.
- `src/app/terminal-view.component.ts` and `.css`: the terminal (xterm.js), its buttons,
  reconnecting and resizing.
- `src/app/toolbox-pod.ts`: the user's toolbox pod: created when needed, waited for, replaced,
  removed.
- `src/app/toolbox-objects.ts`: what a toolbox pod is: its name, image, labels, pod and
  ConfigMap objects, and how its state reads.
- `src/app/session-token.ts`: passes the user's session token to the pod's `vks-terminal-auth`.
- `src/app/pod-exec.ts`: the exec websocket protocol: a shell in a terminal, or a command
  without one.
- `src/app/pod-commands.ts`: the commands the page runs in the pod: the user's shell (dtach,
  stty) and `vks-terminal-auth token`.
- `src/app/vcfa.ts`: the API calls, as the signed-in user.
- `src/app/kubernetes-objects.ts`: the parts of the Kubernetes objects the page reads.
- `src/app/plugin-settings.ts`: the environment settings `install-plugin` adds
  (`assets/config.json`).
- `.npmrc`, `.prettierrc.json`, `zip.mjs`, `install-plugin`: install, format, package and
  publish, as above.
