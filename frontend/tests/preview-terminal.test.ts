import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import TerminalSample from '../src/lib/components/editor/previews/TerminalSample.svelte';
import * as theme from '../src/lib/stores/theme.svelte';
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
    const {target} = render(TerminalSample, {});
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

test('AC-O.62: 17 rows with the text of design section 6.2', async () => {
    const t = await open();
    expect(all(t, 'term-row').map(r => norm(r.textContent))).toEqual([
        '',
        'aether main ls',
        'drwxr-xr-x - user 29 Nov frontend',
        'drwxr-xr-x - user 29 Nov internal',
        '-rw-r--r-- 14k user 29 Nov app.go',
        '-rw-r--r-- 1.2k user 29 Nov go.mod',
        '',
        'aether main g status -sb',
        '## main...origin/main',
        'M frontend/src/App.svelte',
        'A internal/theme/preview.go',
        '?? .staff/',
        '',
        'aether main ? for i in {0..15}; do printf "\\e[48;5;%sm " $i; done',
        '',
        '',
        'aether main ?',
    ]);
});

test('AC-O.62: each prompt part has color 6', async () => {
    const t = await open();
    const parts = all(t, 'prompt');
    // 3 prompts without the ? and 2 with it, 3 or 4 parts each.
    expect(parts.length).toBe(2 * 3 + 2 * 4);
    for (const p of parts) expect(p.style.color).toBe(rgb(P[6]));
    expect(parts.map(p => norm(p.textContent)).filter(Boolean)).toEqual([
        'aether',
        'main',
        'aether',
        'main',
        'aether',
        'main',
        '?',
        'aether',
        'main',
        '?',
    ]);
    // The chevron is an inline SVG, not a text glyph.
    expect(all(t, 'prompt').filter(p => p.querySelector('svg')).length).toBe(4);
    expect(t.textContent).not.toContain('❯');
});

test('AC-O.62: 16 color cells with 1 shared parent and no border', async () => {
    const t = await open();
    const cells = all(t, 'color-cell');
    expect(cells.length).toBe(16);
    expect(new Set(cells.map(c => c.parentElement)).size).toBe(1);
    cells.forEach((c, i) => {
        expect(c.style.backgroundColor).toBe(rgb(P[i]));
        expect(c.style.border).toBe('');
        expect(c.style.outline).toBe('');
        expect(c.className).not.toMatch(/border|outline|ring/);
    });
});

test('AC-O.62: no warning or error text, and the cursor uses bright_fg', async () => {
    const t = await open();
    expect(t.textContent).not.toContain('warning:');
    expect(t.textContent).not.toContain('error:');
    const cursor = all(t, 'cursor');
    expect(cursor.length).toBe(1);
    expect(cursor[0].style.backgroundColor).toBe(rgb('#e3e6f4'));
});

test('AC-O.62: eza and git colors follow the Omarchy ANSI mapping', async () => {
    const t = await open();
    const rows = all(t, 'term-row');
    expect(span(rows[2], 'user').style.color).toBe(rgb(P[3]));
    expect(span(rows[2], '29 Nov').style.color).toBe(rgb(P[4]));
    const dir = span(rows[2], 'frontend');
    expect(dir.style.color).toBe(rgb(P[4]));
    expect(dir.style.fontWeight).toBe('700');
    expect(span(rows[4], 'app.go').style.color).toBe('');
    expect(span(rows[8], 'main').style.color).toBe(rgb(P[2]));
    expect(span(rows[8], 'origin/main').style.color).toBe(rgb(P[1]));
    expect(span(rows[9], 'M').style.color).toBe(rgb(P[1]));
    expect(span(rows[10], 'A').style.color).toBe(rgb(P[2]));
    expect(span(rows[11], '??').style.color).toBe(rgb(P[1]));
});

test('AC-O.55, AC-O.57: root, window colors and live accent with no apply', async () => {
    const t = await open();
    const root = t.querySelector<HTMLElement>('[data-preview-sample]')!;
    expect(root.getAttribute('role')).toBe('img');
    expect(root.getAttribute('aria-label')).toBe('Terminal sample');
    expect([...root.children].every(c => c.ariaHidden === 'true')).toBe(true);
    expect(root.querySelector('button, a, input, [tabindex]')).toBeNull();
    const win = all(t, 'window')[0];
    expect(win.style.backgroundColor).toBe(rgb(P[0]));
    expect(win.style.color).toBe(rgb(P[7]));
    expect(win.style.borderColor).toBe(rgb('#ff9e3b'));
    theme.setExtendedColors({
        ...theme.getExtendedColors(),
        accent: '#86a9ff',
    });
    flushSync();
    expect(win.style.borderColor).toBe(rgb('#86a9ff'));
    expect(ApplyTheme).not.toHaveBeenCalled();
});

test('AC-O.55: two renders give the same markup', async () => {
    const a = (await open()).innerHTML;
    const b = (await open()).innerHTML;
    expect(a).toBe(b);
});

test('AC-O.66: no theme token class inside the sample except the frame', async () => {
    const t = await open();
    const win = all(t, 'window')[0];
    const bad = [win, ...win.querySelectorAll('*')].filter(el =>
        /\b(text-fg|bg-bg|border-border|text-accent)/.test(
            el.getAttribute('class') ?? ''
        )
    );
    expect(bad).toEqual([]);
});
