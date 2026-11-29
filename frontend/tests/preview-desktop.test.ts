import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import DesktopSample from '../src/lib/components/editor/previews/DesktopSample.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
import {setCachedImage} from '../src/lib/stores/imagecache.svelte';
import {THEME_APPLIED} from '../src/lib/constants/messages';
import {render, settle} from './setup';

const ApplyTheme = vi.fn();
vi.mock('../wailsjs/go/main/App', () => ({
    ApplyTheme: (...a: unknown[]) => ApplyTheme(...a),
}));

const P = [
    '#0e1226',
    '#f2557a',
    '#8ee07a',
    '#f5c451',
    '#5b8cff',
    '#c070f0',
    '#40d0d0',
    '#d9def0',
    '#2a2f55',
    '#ff6b8f',
    '#a6f294',
    '#ffd36b',
    '#7aa2ff',
    '#d48cff',
    '#5ee6e6',
    '#f4f6ff',
];

const rgb = (hex: string) => {
    const n = parseInt(hex.slice(1), 16);
    return `rgb(${n >> 16}, ${(n >> 8) & 255}, ${n & 255})`;
};
const norm = (s: string | null) => (s ?? '').replace(/\s+/g, ' ').trim();

beforeEach(() => {
    theme.reset();
    theme.setPalette([...P]);
    theme.setExtendedColors({
        accent: '#ff9e3b',
        cursor: '#d9def0',
        selection_foreground: '#0e1226',
        selection_background: '#d9def0',
    });
    ApplyTheme.mockReset();
});

async function open() {
    const {target} = render(DesktopSample, {});
    await settle();
    return target;
}
const all = (t: HTMLElement, part: string) => [
    ...t.querySelectorAll<HTMLElement>(`[data-part="${part}"]`),
];
const span = (row: HTMLElement, text: string) =>
    [...row.querySelectorAll<HTMLElement>('span')].find(
        s => s.textContent === text
    )!;
const INACTIVE = 'rgba(89, 89, 89, 0.667)';

test('AC-O.56: the bar, the workspaces, the clock and the 4 icons', async () => {
    const t = await open();
    const bar = all(t, 'bar')[0];
    expect(bar.style.backgroundColor).toBe(rgb(P[0]));
    expect(bar.style.color).toBe(rgb(P[7]));
    const slots = all(t, 'workspace');
    expect(slots.length).toBe(5);
    expect(slots[0].querySelectorAll('svg').length).toBe(1);
    expect(slots[0].textContent?.trim()).toBe('');
    expect(slots.slice(1).map(s => s.textContent?.trim())).toEqual([
        '2',
        '3',
        '4',
        '5',
    ]);
    expect(slots.map(s => s.style.opacity)).toEqual([
        '1',
        '1',
        '0.5',
        '0.5',
        '0.5',
    ]);
    for (const s of slots) expect(s.style.backgroundColor).toBe('');
    expect(all(t, 'clock')[0].textContent).toBe('Sunday 10:24');
    const icons = all(t, 'bar-icon');
    expect(icons.length).toBe(4);
    for (const i of icons) expect(i.querySelectorAll('svg').length).toBe(1);
    expect(bar.textContent?.replace(/\s+/g, '')).toBe('2345Sunday10:24');
    // Every text and icon of the bar takes the color of the bar.
    for (const el of bar.querySelectorAll<HTMLElement>('*')) {
        expect(el.style.color).not.toBe(rgb(P[1]));
        if (el.style.color) expect(el.style.color).toBe(rgb(P[7]));
    }
});

test('AC-O.57: the accent border of window 1, the inactive border of 2 and 3', async () => {
    const t = await open();
    const wins = all(t, 'window');
    expect(wins.length).toBe(3);
    for (const w of wins) {
        expect(w.style.backgroundColor).toBe(rgb(P[0]));
        expect(w.style.color).toBe(rgb(P[7]));
    }
    expect(wins[0].style.borderColor).toBe(rgb('#ff9e3b'));
    expect(wins[1].style.borderColor).toBe(INACTIVE);
    expect(wins[2].style.borderColor).toBe(INACTIVE);
    theme.setExtendedColors({
        ...theme.getExtendedColors(),
        accent: '#86a9ff',
    });
    flushSync();
    expect(wins[0].style.borderColor).toBe(rgb('#86a9ff'));
    expect(ApplyTheme).not.toHaveBeenCalled();
});

test('AC-O.58: window 1 holds 13 rows with the text of design section 5.3', async () => {
    const t = await open();
    const win = all(t, 'window')[0];
    const rows = [
        ...win.querySelectorAll<HTMLElement>('[data-part="term-row"]'),
    ];
    expect(rows.map(r => norm(r.textContent))).toEqual([
        '',
        'aether main g status -sb',
        '## main...origin/main',
        'M frontend/src/App.svelte',
        'A internal/theme/preview.go',
        '?? .staff/',
        '',
        'aether main ? ls',
        'drwxr-xr-x - user 29 Nov frontend',
        'drwxr-xr-x - user 29 Nov internal',
        '-rw-r--r-- 14k user 29 Nov app.go',
        '',
        'aether main ?',
    ]);
    expect(win.textContent).not.toContain('❯');
});

test('AC-O.58: prompt, git, eza and cursor colors', async () => {
    const t = await open();
    const win = all(t, 'window')[0];
    const prompts = [
        ...win.querySelectorAll<HTMLElement>('[data-part="prompt"]'),
    ];
    expect(prompts.length).toBe(3 + 4 + 4);
    for (const p of prompts) expect(p.style.color).toBe(rgb(P[6]));
    const rows = [
        ...win.querySelectorAll<HTMLElement>('[data-part="term-row"]'),
    ];
    const aether = span(rows[1], 'aether');
    expect(aether.style.fontWeight).toBe('700');
    expect(span(rows[1], 'main').style.fontStyle).toBe('italic');
    expect(span(rows[3], 'M').style.color).toBe(rgb(P[1]));
    expect(span(rows[4], 'A').style.color).toBe(rgb(P[2]));
    expect(span(rows[5], '??').style.color).toBe(rgb(P[1]));
    for (const i of [8, 9, 10]) {
        expect(span(rows[i], 'user').style.color).toBe(rgb(P[3]));
        expect(span(rows[i], '29 Nov').style.color).toBe(rgb(P[4]));
    }
    for (const [i, name] of [
        [8, 'frontend'],
        [9, 'internal'],
    ] as const) {
        const dir = span(rows[i], name);
        expect(dir.style.color).toBe(rgb(P[4]));
        expect(dir.style.fontWeight).toBe('700');
    }
    // The file name has no own color. It takes the window text color P7.
    const file = span(rows[10], 'app.go');
    expect(file.style.color).toBe('');
    expect(getComputedStyle(file).color).toBe(rgb(P[7]));
    const cursor = all(t, 'cursor');
    expect(cursor.length).toBe(1);
    expect(cursor[0].style.backgroundColor).toBe(rgb('#e3e6f4'));
});

test('AC-O.59: window 2 holds 6 code rows and a status line', async () => {
    const t = await open();
    const win = all(t, 'window')[1];
    const rows = [
        ...win.querySelectorAll<HTMLElement>('[data-part="code-row"]'),
    ];
    expect(rows.map(r => r.textContent)).toEqual([
        '-- Choose the colorscheme.',
        'local M = {}',
        'function M.setup(name)',
        '  local ok, err = pcall(vim.cmd.colorscheme',
        '  return ok',
        'end',
    ]);
    const line = win.querySelector<HTMLElement>('[data-part="statusline"]')!;
    expect(line.textContent).toContain('NORMAL');
    expect(line.textContent).toContain('lua/theme.lua');
    expect(line.textContent).toContain('3:6');
});

test('W-2: windows 1 and 2 share the font size, and the long code row clips', async () => {
    const t = await open();
    const wins = all(t, 'window');
    // Windows 1 and 2 use 1 font scale at each sample width.
    expect(wins[0].style.fontSize).not.toBe('');
    expect(wins[1].style.fontSize).toBe(wins[0].style.fontSize);
    // A code row cuts its text at the window edge. It does not shrink.
    const row = wins[1].querySelectorAll<HTMLElement>(
        '[data-part="code-row"]'
    )[3];
    expect(row.textContent).toBe('  local ok, err = pcall(vim.cmd.colorscheme');
    expect(row.parentElement!.className).toContain('overflow-hidden');
    expect(row.parentElement!.className).toContain('whitespace-pre');
});

test('AC-O.59: window 3 holds 3 rounded SVG frames and the selected row', async () => {
    const t = await open();
    const win = all(t, 'window')[2];
    const boxes = [...win.querySelectorAll('[data-part="btop-box"]')];
    expect(boxes.length).toBe(3);
    for (const b of boxes) {
        expect(b.tagName.toLowerCase()).toBe('rect');
        expect(b.getAttribute('rx')).toBe('4');
    }
    expect(boxes.map(b => b.getAttribute('stroke'))).toEqual([
        P[5],
        P[2],
        '#ff9e3b',
    ]);
    const text = norm(win.textContent);
    for (const label of ['1cpu', '2mem', '4proc']) {
        expect(text).toContain(label);
    }
    expect(text).not.toContain('net');
    const sel = all(t, 'btop-selected')[0];
    expect(norm(sel.textContent)).toBe('1423 hyprland 4.2');
    // The default selection pair gives lighten(bg, 10).
    expect(sel.style.backgroundColor).toBe(rgb('#262a3c'));
    expect(sel.style.color).toBe(rgb('#ff9e3b'));
});

test('AC-O.60: the notification card with the title of the apply toast', async () => {
    const t = await open();
    const card = all(t, 'notification')[0];
    expect(card.style.backgroundColor).toBe(rgb(P[0]));
    expect(card.style.borderColor).toBe(rgb('#ff9e3b'));
    const glyph = card.querySelectorAll('svg');
    expect(glyph.length).toBe(1);
    expect(glyph[0].parentElement!.style.color).toBe(rgb('#ff9e3b'));
    expect(norm(card.textContent)).toBe(THEME_APPLIED);
    expect(card.textContent?.trim()).toBe('Theme applied');
    expect(card.style.color).toBe(rgb(P[7]));
});

test('AC-O.61: the wallpaper layer shows the cached image, else black', async () => {
    const layer = (t: HTMLElement) => all(t, 'wallpaper')[0];
    // No wallpaper path.
    let t = await open();
    expect(layer(t).style.backgroundColor).toBe('rgb(0, 0, 0)');
    expect(layer(t).style.backgroundImage).toBe('');
    // A palette with a light color 0 is black too.
    theme.setPalette(['#eff1f5', ...P.slice(1, 7), '#4c4f69', ...P.slice(8)]);
    theme.setLightMode(true);
    flushSync();
    expect(layer(t).style.backgroundColor).toBe('rgb(0, 0, 0)');
    // A path with no cached image is black.
    theme.setWallpaperPath('/w/a.jpg');
    flushSync();
    expect(layer(t).style.backgroundColor).toBe('rgb(0, 0, 0)');
    expect(layer(t).style.backgroundImage).toBe('');
    // The cached image shows, and the layer has no child.
    setCachedImage('/w/a.jpg', 'data:image/png;base64,AAAA');
    flushSync();
    expect(layer(t).style.backgroundImage).toContain('data:image/png');
    expect(layer(t).className).toContain('bg-cover');
    expect(layer(t).children.length).toBe(0);
    t = await open();
    expect(layer(t).style.backgroundImage).toContain('data:image/png');
});

test('AC-O.55, AC-O.66: root, children and fixed colors', async () => {
    const t = await open();
    const root = t.querySelector<HTMLElement>('[data-preview-sample]')!;
    expect(root.getAttribute('role')).toBe('img');
    expect(root.getAttribute('aria-label')).toBe('Desktop sample');
    expect([...root.children].every(c => c.ariaHidden === 'true')).toBe(true);
    expect(root.querySelector('button, a, input, [tabindex]')).toBeNull();
    const bad = [...root.querySelectorAll('*')].filter(el =>
        /\b(text-fg|bg-bg|border-border|text-accent)/.test(
            el.getAttribute('class') ?? ''
        )
    );
    expect(bad).toEqual([]);
});
