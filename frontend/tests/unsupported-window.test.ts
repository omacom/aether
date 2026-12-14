import {beforeEach, expect, test, vi} from 'vitest';
import Root from '../src/Root.svelte';
import {UNREADABLE_LINES} from '../src/lib/constants/support';
import {
    ApplyBlueprint,
    ApplyTheme,
    ApplyWallpaperOnly,
    ExportTheme,
    ExtractColors,
    GetSupportStatus,
    ListBlueprints,
    ListGitHubImages,
    SaveAndApplyTheme,
    ScanLocalWallpapers,
    SearchWallhaven,
} from '../wailsjs/go/main/App';
import {WindowShow} from '../wailsjs/runtime/runtime';
import {render, settle} from './setup';

const {appLoads} = vi.hoisted(() => ({appLoads: {count: 0}}));

// A stand-in for App.svelte. The factory runs only when Root loads App.svelte.
vi.mock('../src/App.svelte', async () => {
    appLoads.count++;
    return import('./AppStandIn.svelte');
});
vi.mock('../wailsjs/go/main/App', () => ({
    GetSupportStatus: vi.fn(),
    ApplyTheme: vi.fn(),
    SaveAndApplyTheme: vi.fn(),
    ApplyBlueprint: vi.fn(),
    ApplyWallpaperOnly: vi.fn(),
    ExtractColors: vi.fn(),
    ExportTheme: vi.fn(),
    ListBlueprints: vi.fn(),
    ScanLocalWallpapers: vi.fn(),
    SearchWallhaven: vi.fn(),
    ListGitHubImages: vi.fn(),
}));
vi.mock('../wailsjs/runtime/runtime', () => ({WindowShow: vi.fn()}));

// The lines that omarchy.SupportMessage returns in Go.
const LINE_1 = 'Aether needs Omarchy 4.5 or later';
const UPDATE =
    'To update Omarchy, run omarchy-update in a terminal. Then start Aether again.';
const OLD = {
    state: 'old',
    output: '4.0.6-1',
    lines: [LINE_1, 'This system has Omarchy 4.0.6-1.', UPDATE],
};
const UNREADABLE = {
    state: 'unreadable',
    output: '',
    lines: [LINE_1, 'Aether cannot read the Omarchy version.', UPDATE],
};
const NOT_FOUND = {
    state: 'not-found',
    output: '',
    lines: [
        LINE_1,
        'Aether cannot find Omarchy on this system.',
        'Install Omarchy 4.5 or later. Then start Aether again.',
    ],
};
const UNVERIFIED = {
    state: 'unverified',
    output: 'dev (37c13fc9b1)',
    lines: [
        LINE_1,
        'Aether cannot verify compatibility for the linked Omarchy checkout.',
        'Make sure the linked Omarchy checkout is a 4.5 or later git checkout, or unlink it. Then start Aether again.',
    ],
};

const GUARDED = [
    ApplyTheme,
    SaveAndApplyTheme,
    ApplyBlueprint,
    ApplyWallpaperOnly,
    ExtractColors,
    ExportTheme,
    ListBlueprints,
    ScanLocalWallpapers,
    SearchWallhaven,
    ListGitHubImages,
];

beforeEach(() => {
    vi.clearAllMocks();
    appLoads.count = 0;
    document.body.innerHTML = '';
});

async function start(support: unknown) {
    vi.mocked(GetSupportStatus).mockResolvedValue(support as never);
    const view = render(Root, {});
    await settle();
    return view;
}

function textOf(target: HTMLElement) {
    return (target.textContent ?? '').replace(/\s+/g, ' ').trim();
}

function paragraphs(target: HTMLElement) {
    return [...target.querySelectorAll('p')].map(p =>
        (p.textContent ?? '').replace(/\s+/g, ' ').trim()
    );
}

function expectOnlyMessage(target: HTMLElement, lines: string[]) {
    expect(target.querySelectorAll('main')).toHaveLength(1);
    expect(target.querySelector('main > div > h1')).not.toBeNull();
    expect(target.querySelectorAll('h1')).toHaveLength(1);
    expect(target.querySelector('h1')!.textContent!.trim()).toBe(lines[0]);
    expect(paragraphs(target)).toEqual([lines[1], lines[2]]);
    expect(textOf(target)).toBe(lines.join(' '));
    expect(
        target.querySelectorAll(
            'button, a, input, select, textarea, nav, [role="tab"], [tabindex]'
        )
    ).toHaveLength(0);
}

test('old shows the 3 lines, with the command in a code element', async () => {
    const {target} = await start(OLD);

    expectOnlyMessage(target, OLD.lines);
    const code = target.querySelectorAll('code');
    expect(code).toHaveLength(1);
    expect(code[0].textContent).toBe('omarchy-update');
    expect(code[0].className).toContain('font-mono');
    expect(WindowShow).toHaveBeenCalledTimes(1);
    expect(appLoads.count).toBe(0);
});

test('unreadable shows its line 2 and the update line', async () => {
    const {target} = await start(UNREADABLE);

    expectOnlyMessage(target, UNREADABLE.lines);
    expect(paragraphs(target)[0]).toBe(
        'Aether cannot read the Omarchy version.'
    );
    expect(target.querySelectorAll('code')).toHaveLength(1);
    expect(appLoads.count).toBe(0);
});

test('not found shows its line 2 and the install line, with no code', async () => {
    const {target} = await start(NOT_FOUND);

    expectOnlyMessage(target, NOT_FOUND.lines);
    expect(paragraphs(target)[0]).toBe(
        'Aether cannot find Omarchy on this system.'
    );
    expect(paragraphs(target)[1]).toBe(
        'Install Omarchy 4.5 or later. Then start Aether again.'
    );
    expect(target.querySelectorAll('code')).toHaveLength(0);
    expect(appLoads.count).toBe(0);
});

test('unverified linked checkout shows its message with no update code', async () => {
    const {target} = await start(UNVERIFIED);

    expectOnlyMessage(target, UNVERIFIED.lines);
    expect(paragraphs(target)[0]).toBe(
        'Aether cannot verify compatibility for the linked Omarchy checkout.'
    );
    expect(paragraphs(target)[1]).toBe(
        'Make sure the linked Omarchy checkout is a 4.5 or later git checkout, or unlink it. Then start Aether again.'
    );
    expect(target.querySelectorAll('code')).toHaveLength(0);
    expect(appLoads.count).toBe(0);
});

test('the blocked window takes no key and calls no action', async () => {
    const {target} = await start(OLD);
    const before = target.innerHTML;

    const keys: KeyboardEventInit[] = [
        {key: 'p', ctrlKey: true},
        {key: 'b', ctrlKey: true},
        {key: 'Enter', ctrlKey: true},
        {key: 'j', ctrlKey: true},
        {key: 'z', ctrlKey: true},
        {key: '?'},
        {key: 'Escape'},
    ];
    vi.useFakeTimers();
    try {
        for (const init of keys) {
            for (const el of [document.body, window]) {
                el.dispatchEvent(
                    new KeyboardEvent('keydown', {...init, bubbles: true})
                );
            }
        }
        await vi.advanceTimersByTimeAsync(2000);
    } finally {
        vi.useRealTimers();
    }
    await settle();

    expect(target.innerHTML).toBe(before);
    for (const fn of GUARDED) expect(fn).toHaveBeenCalledTimes(0);
    expect(GetSupportStatus).toHaveBeenCalledTimes(1);
});

test('a rejected GetSupportStatus shows the unreadable lines', async () => {
    vi.mocked(GetSupportStatus).mockRejectedValue(new Error('no bridge'));
    const {target} = render(Root, {});
    await settle();

    expectOnlyMessage(target, [...UNREADABLE_LINES]);
    expect(paragraphs(target)[0]).toBe(
        'Aether cannot read the Omarchy version.'
    );
    expect(WindowShow).toHaveBeenCalledTimes(1);
    expect(appLoads.count).toBe(0);
});

test('supported renders the app and no blocking message', async () => {
    const {target} = await start({
        state: 'supported',
        output: '4.5.0-2',
        lines: [],
    });

    expect(target.querySelector('[data-testid="app-stand-in"]')).not.toBeNull();
    expect(target.querySelector('h1')).toBeNull();
    expect(appLoads.count).toBe(1);
    expect(WindowShow).not.toHaveBeenCalled();
});
