// The environment settings the provider adds when installing the plugin: install-plugin puts them
// in the plugin's own files, as assets/config.json.

// The address the plugin's files are served from (webpack sets it from remoteEntry.js).
declare const __webpack_public_path__: string;

/** Environment settings the provider adds when installing the plugin (assets/config.json). */
export interface PluginSettings {
  vcfaUrl: string;
  ca: string;
}

/**
 * The plugin's settings. Without assets/config.json, or without a VCF Automation address for pods
 * in it, pods use the address of the portal the page was opened from.
 */
export async function readSettings(): Promise<PluginSettings> {
  const base =
    typeof __webpack_public_path__ === 'string' && __webpack_public_path__
      ? __webpack_public_path__
      : './';
  const res = await fetch(`${base}assets/config.json`, {
    credentials: 'same-origin',
    cache: 'no-cache',
  });
  if (res.status !== 404 && !res.ok) {
    throw new Error(`Could not read the plugin's config.json (HTTP ${res.status}).`);
  }
  const c: Partial<PluginSettings> = res.status === 404 ? {} : await res.json();
  return {
    vcfaUrl: (c.vcfaUrl || location.origin).replace(/\/+$/, ''),
    ca: c.ca || '',
  };
}
