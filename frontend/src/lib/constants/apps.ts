type SpecialAppFlag = 'includeZed' | 'includeVscode' | 'includeNeovim';

// The settings flag that goes with an app key. `setAppIncluded` keeps the flag
// and the `includedApps` entry in step.
export const SPECIAL_APP_FLAGS: Record<string, SpecialAppFlag> = {
    zed: 'includeZed',
    vscode: 'includeVscode',
    neovim: 'includeNeovim',
};

// Pretty labels for known templates. Anything not listed falls back to a
// title-cased version of the key.
const APP_LABELS: Record<string, string> = {
    zed: 'Zed',
    vscode: 'VS Code',
    neovim: 'Neovim',
    alacritty: 'Alacritty',
    btop: 'Btop',
    chromium: 'Chromium',
    colors: 'Colors (.toml)',
    foot: 'Foot',
    ghostty: 'Ghostty',
    hyprland: 'Hyprland',
    hyprlock: 'Hyprlock',
    kitty: 'Kitty',
    mako: 'Mako',
    swayosd: 'SwayOSD',
    vencord: 'Vencord',
    walker: 'Walker',
    warp: 'Warp',
    waybar: 'Waybar',
    wofi: 'Wofi',
    zellij: 'Zellij',
};

export function appLabel(key: string): string {
    return APP_LABELS[key] ?? key.charAt(0).toUpperCase() + key.slice(1);
}
