import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import PreviewSection from '../src/lib/components/editor/PreviewSection.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import * as ui from '../src/lib/stores/ui.svelte';
import {render, settle} from './setup';

const ApplyTheme = vi.fn();
vi.mock('../wailsjs/go/main/App', () => ({
    ApplyTheme: (...a: unknown[]) => ApplyTheme(...a),
}));

const PALETTE = [
    '#0e1226',
    '#f2557a',
    '#8ee07a',
    '#f5c451',
    '#5b8cff',
    '#c070f0',
    '#40d0d0',
    '#d9def0',
    '#2a2f55',
    ...Array(7).fill('#ffffff'),
];

const rgb = (hex: string) => {
    const n = parseInt(hex.slice(1), 16);
    return `rgb(${n >> 16}, ${(n >> 8) & 255}, ${n & 255})`;
};

beforeEach(() => {
    theme.reset();
    theme.setPalette([...PALETTE]);
    ui.setPreviewTab('desktop');
    ApplyTheme.mockReset();
});

const tabs = (t: HTMLElement) => [
    ...t.querySelectorAll<HTMLElement>('[role="tab"]'),
];

test('AC-E.37: heading, hint and 3 tabs with Desktop open first', async () => {
    const {target} = render(PreviewSection, {});
    await settle();
    expect(target.querySelector('h2')?.textContent?.trim()).toBe('Preview');
    expect(target.textContent).toContain('How the palette lands in your apps');
    expect(tabs(target).map(t => t.textContent?.trim())).toEqual([
        'Desktop',
        'Terminal',
        'Neovim',
    ]);
    expect(tabs(target).map(t => t.getAttribute('aria-selected'))).toEqual([
        'true',
        'false',
        'false',
    ]);
    expect(
        target.querySelector('[data-preview-sample="desktop"]')
    ).not.toBeNull();
});

test('AC-E.37: a tab click opens its sample and the choice stays in the store', async () => {
    const {target} = render(PreviewSection, {});
    await settle();
    tabs(target)[2].click();
    flushSync();
    expect(ui.getPreviewTab()).toBe('neovim');
    expect(tabs(target)[2].getAttribute('aria-selected')).toBe('true');
    expect(tabs(target)[0].getAttribute('aria-selected')).toBe('false');
    expect(
        target.querySelector('[data-preview-sample="neovim"]')
    ).not.toBeNull();
});

test('AC-O.55: each tab is an image with a label and 2 renders match', async () => {
    const {target} = render(PreviewSection, {});
    await settle();
    for (const [i, label] of [
        'Desktop sample',
        'Terminal sample',
        'Neovim sample',
    ].entries()) {
        tabs(target)[i].click();
        flushSync();
        const root = target.querySelector<HTMLElement>('[data-part="sample"]')!;
        expect(root.getAttribute('role')).toBe('img');
        expect(root.getAttribute('aria-label')).toBe(label);
        expect([...root.children].every(c => c.ariaHidden === 'true')).toBe(
            true
        );
        expect(root.querySelector('button, a, input, [tabindex]')).toBeNull();
        const first = root.outerHTML;
        const again = render(PreviewSection, {});
        await settle();
        const other = [
            ...again.target.querySelectorAll<HTMLElement>('[role="tab"]'),
        ];
        other[i].click();
        flushSync();
        expect(
            again.target.querySelector<HTMLElement>('[data-part="sample"]')!
                .outerHTML
        ).toBe(first);
        await again.destroy();
    }
});

test('AC-O.57: the 3 windows use color 0, color 7 and the accent border', async () => {
    theme.setExtendedColors({accent: '#ff9e3b'});
    const {target} = render(PreviewSection, {});
    await settle();
    for (const i of [0, 1, 2]) {
        tabs(target)[i].click();
        flushSync();
        const win = target.querySelector<HTMLElement>('[data-part="window"]')!;
        expect(win.style.backgroundColor).toBe(rgb(PALETTE[0]));
        expect(win.style.color).toBe(rgb(PALETTE[7]));
        expect(win.style.borderColor).toBe(rgb('#ff9e3b'));
    }
    theme.setExtendedColors({accent: '#86a9ff'});
    flushSync();
    expect(
        target.querySelector<HTMLElement>('[data-part="window"]')!.style
            .borderColor
    ).toBe(rgb('#86a9ff'));
    expect(ApplyTheme).not.toHaveBeenCalled();
});
