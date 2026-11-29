import {expect, test, vi} from 'vitest';
import SettingsScreen from '../src/lib/components/screens/SettingsScreen.svelte';
import ExportThemeDialog from '../src/lib/components/layout/ExportThemeDialog.svelte';
import {render, settle} from './setup';

vi.mock(
    '../src/lib/components/settings/SettingsView.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/sidebar/NeovimThemes.svelte',
    () => import('./Empty.svelte')
);
vi.mock(
    '../src/lib/components/layout/AboutView.svelte',
    () => import('./Empty.svelte')
);
vi.mock('../src/lib/stores/omarchy.svelte', () => ({
    initOmarchyCapabilities: vi.fn().mockResolvedValue(undefined),
    getOmarchyCapabilities: () => ({overrideApps: []}),
}));
vi.mock('../wailsjs/go/main/App', () => ({}));

const text = (target: HTMLElement) =>
    target.textContent?.replace(/\s+/g, ' ').trim() ?? '';

// AC-O.24
test('Settings shows Wallpapers, Neovim and About, with no App templates section', async () => {
    const {target} = render(SettingsScreen, {});
    await settle();
    expect(
        [...target.querySelectorAll('h2')].map(h => h.textContent?.trim())
    ).toEqual(['Wallpapers', 'Neovim', 'About']);
    expect(text(target)).not.toContain('App templates');
});

// AC-O.26
test('the Export dialog shows the name field, the native text and the install checkbox, with no app list', async () => {
    const {target} = render(ExportThemeDialog, {open: true, onclose() {}});
    await settle();
    const dialog = document.body;
    expect(dialog.querySelector('input[type="text"]')).not.toBeNull();
    expect(text(dialog)).toContain(
        'Exports a native colors.toml theme. Omarchy generates and reloads application themes when it is applied.'
    );
    expect(dialog.querySelector('[role="checkbox"]')?.textContent?.trim()).toBe(
        'Install as Omarchy theme'
    );
    expect(dialog.querySelectorAll('[role="checkbox"]')).toHaveLength(1);
    expect(text(dialog)).not.toContain('Include apps');
    expect(target).toBeTruthy();
});
