// VKS Terminal's version (../VERSION, which package.json carries), set by webpack.config.js when the
// plugin is built. The toolbox images this plugin asks for carry the same version in their tag.
declare const VKS_TERMINAL_VERSION: string;

export const VERSION: string = VKS_TERMINAL_VERSION;
