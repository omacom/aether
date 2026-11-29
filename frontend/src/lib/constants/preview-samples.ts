import type {PreviewRoles} from '$lib/utils/preview-roles';

export type RoleName = keyof PreviewRoles;

/** One run of text. No role means the window text color. */
export type Seg = {
    text: string;
    role?: RoleName;
    italic?: boolean;
    bold?: boolean;
};

const s = (text: string, role?: RoleName, style?: 'i' | 'b' | 'ib'): Seg => ({
    text,
    role,
    italic: style === 'i' || style === 'ib' || undefined,
    bold: style === 'b' || style === 'ib' || undefined,
});

// ---------------------------------------------------------------------------
// Terminal rows. Design sections 5.3 and 6.2. Colors follow the ANSI mapping
// of the Omarchy Alacritty theme, the Starship prompt, git and eza.
// ---------------------------------------------------------------------------

export type TermRow =
    | {kind: 'blank'}
    | {kind: 'prompt'; dirty: boolean; cmd: string}
    | {kind: 'cursor'; dirty: boolean}
    | {kind: 'text'; segs: Seg[]}
    | {kind: 'cells'};

const PERM_ROLE: Record<string, RoleName | undefined> = {
    r: 'yellow',
    w: 'red',
    x: 'green',
    '-': 'muted',
};

/** One `eza -lh` row with no file icon. */
function eza(dir: boolean, size: string, name: string): TermRow {
    const perm = (dir ? 'd' : '-') + (dir ? 'rwxr-xr-x' : 'rw-r--r--');
    const segs: Seg[] = [...perm].map((ch, i) =>
        i === 0 && dir ? s(ch, 'blue', 'b') : s(ch, PERM_ROLE[ch])
    );
    segs.push(
        s(' '),
        s(size.padStart(4), 'green'),
        s(' '),
        s('user', 'yellow'),
        s(' '),
        s('29 Nov', 'blue'),
        s(' '),
        dir ? s(name, 'blue', 'b') : s(name)
    );
    return {kind: 'text', segs};
}

const BLANK: TermRow = {kind: 'blank'};

export const TERMINAL_ROWS: TermRow[] = [
    BLANK,
    {kind: 'prompt', dirty: false, cmd: 'ls'},
    eza(true, '-', 'frontend'),
    eza(true, '-', 'internal'),
    eza(false, '14k', 'app.go'),
    eza(false, '1.2k', 'go.mod'),
    BLANK,
    {kind: 'prompt', dirty: false, cmd: 'g status -sb'},
    {
        kind: 'text',
        segs: [s('## '), s('main', 'green'), s('...'), s('origin/main', 'red')],
    },
    {
        kind: 'text',
        segs: [s(' '), s('M', 'red'), s(' frontend/src/App.svelte')],
    },
    {kind: 'text', segs: [s('A', 'green'), s('  internal/theme/preview.go')]},
    {kind: 'text', segs: [s('??', 'red'), s(' .staff/')]},
    BLANK,
    {
        kind: 'prompt',
        dirty: true,
        cmd: 'for i in {0..15}; do printf "\\e[48;5;%sm  " $i; done',
    },
    {kind: 'cells'},
    BLANK,
    {kind: 'cursor', dirty: true},
];

// ---------------------------------------------------------------------------
// Neovim rows. Design sections 7.2 and 7.3 (aether.nvim highlight groups).
// ---------------------------------------------------------------------------

export type CodeRow = {sign?: 'change' | 'add'; segs: Seg[]};

const cm = (text: string) => s(text, 'muted', 'i');
const kw = (text: string) => s(text, 'bright_magenta', 'i');
const kf = (text: string) => s(text, 'bright_magenta');
const pu = (text: string) => s(text, 'punct');
const pr = (text: string) => s(text, 'cyan');
const fn = (text: string) => s(text, 'blue', 'b');
const mb = (text: string) => s(text, 'bright_red');

export const CODE_ROWS: CodeRow[] = [
    {segs: [cm('-- Choose the colorscheme for this session.')]},
    {segs: [kw('local'), s(' M = '), pu('{}')]},
    {segs: []},
    {segs: [cm('---@param name string')]},
    {
        sign: 'change',
        segs: [
            kf('function'),
            s(' M'),
            pu('.'),
            fn('setup'),
            pu('('),
            pr('name'),
            pu(')'),
        ],
    },
    {
        sign: 'change',
        segs: [
            s('  '),
            kw('local'),
            s(' ok'),
            pu(','),
            s(' err = '),
            pr('pcall'),
            pu('('),
            mb('vim'),
            pu('.'),
            pr('cmd'),
            pu('.'),
            pr('colorscheme'),
            pu(','),
            s(' name'),
            pu(')'),
        ],
    },
    {segs: [s('  '), kw('if'), s(' '), kw('not'), s(' ok '), kw('then')]},
    {
        sign: 'add',
        segs: [
            s('    '),
            mb('vim'),
            pu('.'),
            fn('notify'),
            pu('('),
            s('"colorscheme failed: "', 'green'),
            s(' .. err'),
            pu(','),
            s(' '),
            mb('vim'),
            pu('.'),
            pr('log'),
            pu('.'),
            pr('levels'),
            pu('.'),
            pr('WARN'),
            pu(')'),
        ],
    },
    {
        sign: 'add',
        segs: [s('    '), kw('return'), s(' '), s('false', 'orange')],
    },
    {segs: [s('  '), kw('end')]},
    {segs: [s('  '), kw('return'), s(' '), s('true', 'orange')]},
    {segs: [kf('end')]},
    {segs: []},
    {segs: [kw('return'), s(' M')]},
];

/** The row with the cursor. Row 6 of the sample. */
export const CURSOR_ROW = 5;

export const NVIM_STATUS = {
    mode: 'NORMAL',
    branch: 'main',
    file: 'lua/theme.lua',
    diff: {added: '+2', changed: '~2', removed: '-0'},
    progress: '42%',
    position: '6:12',
    cmdline: '"lua/theme.lua" 14L, 301B',
};
