// Module federation: the portal loads ./Navigation from remoteEntry.js. Angular and rxjs are
// shared with the portal, which supplies its own copies (as Broadcom's plugins do: any version,
// singleton). @vcfa/container-hooks (Broadcom's plugin API, under a Broadcom licence) is always the
// portal's copy: import: false keeps it out of the plugin's files altogether, so the zip carries no
// Broadcom code. Everything else, such as xterm.js, is bundled. The plugin's version, from
// package.json, is VKS_TERMINAL_VERSION in the code (src/app/version.ts).
const {
  withModuleFederationPlugin,
  shareAll,
} = require('@angular-architects/module-federation/webpack');
const { DefinePlugin } = require('webpack');
const { version } = require('./package.json');

const fromPortal = ['@angular/', 'rxjs', '@vcfa/'];
const portalOnly = ['@vcfa/'];
const startsWithAny = (name, prefixes) => prefixes.some((prefix) => name.startsWith(prefix));

const shared = {};
for (const [name, config] of Object.entries(
  shareAll({ singleton: true, strictVersion: false, requiredVersion: '*' }),
)) {
  if (startsWithAny(name, fromPortal)) {
    shared[name] = startsWithAny(name, portalOnly) ? { ...config, import: false } : config;
  }
}

const config = withModuleFederationPlugin({
  name: 'vks-terminal',
  exposes: { './Navigation': './src/plugin.ts' },
  shared,
});
config.plugins.push(new DefinePlugin({ VKS_TERMINAL_VERSION: JSON.stringify(version) }));
module.exports = config;
