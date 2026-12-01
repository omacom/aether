import {beforeEach, expect, test, vi} from 'vitest';
import {flushSync} from 'svelte';
import NeovimSample from '../src/lib/components/editor/previews/NeovimSample.svelte';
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
    const {target} = render(NeovimSample, {});
    await settle();
    return target;
}
const all = (t: HTMLElement, part: string) => [
    ...t.querySelectorAll<HTMLElement>(`[data-part="${part}"]`),
];
const word = (row: HTMLElement, text: string) =>
    [...row.querySelectorAll<HTMLElement>('span')].find(
        s => s.textContent === text
    )!;

test('AC-O.63: 14 code rows with the text of design section 7.2', async () => {
    const t = await open();
    expect(all(t, 'code-row').map(r => norm(r.textContent))).toEqual([
        '-- Choose the colorscheme for this session.',
        'local M = {}',
        '',
        '---@param name string',
        'function M.setup(name)',
        'local ok, err = pcall(vim.cmd.colorscheme, name)',
        'if not ok then',
        'vim.notify("colorscheme failed: " .. err, vim.log.levels.WARN)',
        'return false',
        'end',
        'return true',
        'end',
        '',
        'return M',
    ]);
    expect(all(t, 'line-nr').map(r => r.textContent)).toEqual(
        Array.from({length: 14}, (_, i) => String(i + 1))
    );
    for (const row of all(t, 'code-row')) expect(row.textContent).not.toBe('~');
});

test('AC-O.63: syntax colors and styles', async () => {
    const t = await open();
    const rows = all(t, 'code-row');
    const comment = word(
        rows[0],
        '-- Choose the colorscheme for this session.'
    );
    expect(comment.style.color).toBe(rgb(P[8]));
    expect(comment.style.fontStyle).toBe('italic');
    const local = word(rows[1], 'local');
    expect(local.style.color).toBe(rgb(P[13]));
    expect(local.style.fontStyle).toBe('italic');
    const fn = word(rows[4], 'function');
    expect(fn.style.color).toBe(rgb(P[13]));
    expect(fn.style.fontStyle).toBe('');
    const setup = word(rows[4], 'setup');
    expect(setup.style.color).toBe(rgb(P[4]));
    expect(setup.style.fontWeight).toBe('700');
    expect(word(rows[7], '"colorscheme failed: "').style.color).toBe(rgb(P[2]));
    expect(word(rows[8], 'false').style.color).toBe(rgb('#f46f8e'));
    expect(word(rows[10], 'true').style.color).toBe(rgb('#f46f8e'));
});

test('AC-O.63: row 6 is the cursor line, line numbers 6 and the rest', async () => {
    const t = await open();
    const rows = all(t, 'code-row');
    const nrs = all(t, 'line-nr');
    expect(rows[5].style.backgroundColor).toBe(rgb('#373b4e'));
    expect(rows[5].parentElement!.style.backgroundColor).toBe(rgb('#373b4e'));
    rows.forEach((r, i) => {
        if (i !== 5) expect(r.style.backgroundColor).toBe('');
    });
    expect(nrs[5].style.color).toBe(rgb('#f46f8e'));
    expect(nrs[5].style.fontWeight).toBe('700');
    nrs.forEach((n, i) => {
        if (i !== 5) {
            expect(n.style.color).toBe(rgb(P[8]));
            expect(n.style.fontWeight).toBe('');
        }
    });
});

test('AC-O.63: status line and command line', async () => {
    const t = await open();
    const sl = all(t, 'statusline')[0];
    expect(sl.style.backgroundColor).toBe(rgb(P[0]));
    for (const text of ['NORMAL', '6:12']) {
        const part = word(sl, text);
        expect(part.style.backgroundColor).toBe(rgb(P[4]));
        expect(part.style.color).toBe(rgb(P[0]));
    }
    expect(norm(sl.textContent)).toBe(
        'NORMAL main lua/theme.lua +2 ~2 -0 42% 6:12'
    );
    expect(word(sl, '+2').style.color).toBe(rgb(P[2]));
    expect(word(sl, '~2').style.color).toBe(rgb('#f46f8e'));
    expect(word(sl, '-0').style.color).toBe(rgb(P[9]));
    expect(sl.querySelector('svg')).not.toBeNull();
    const cmd = all(t, 'cmdline')[0];
    expect(norm(cmd.textContent)).toBe('"lua/theme.lua" 14L, 301B');
    expect(cmd.style.color).toBe(rgb('#a3a7b4'));
});

test('AC-O.63: the git signs follow the changed and added rows', async () => {
    const t = await open();
    const signs = [...t.querySelectorAll<HTMLElement>('i')];
    expect(signs.map(i => i.style.backgroundColor)).toEqual([
        rgb('#f46f8e'),
        rgb('#f46f8e'),
        rgb(P[2]),
        rgb(P[2]),
    ]);
});

test('AC-O.55, AC-O.57: root, window colors and live accent with no apply', async () => {
    const t = await open();
    const root = t.querySelector<HTMLElement>('[data-preview-sample]')!;
    expect(root.getAttribute('role')).toBe('img');
    expect(root.getAttribute('aria-label')).toBe('Neovim sample');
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
