import {expect, test} from 'vitest';
import fixtureJson from './fixtures/preview-roles.json';
import {previewRoles, resolveThemeColors} from '../src/lib/utils/preview-roles';
import {
    contrastRatio,
    darkenRGB,
    lightenRGB,
    mixColors,
} from '../src/lib/utils/color';

// The Go test app_preview_roles_test.go reads the same file and checks the
// keys against the colors.toml that the real writer renders.
const fixture = fixtureJson as {
    cases: {
        name: string;
        palette: string[];
        extended: Record<string, string>;
        lightMode: boolean;
        expected: Record<string, string>;
    }[];
};

// colors.toml key of each role.
const TOML_KEY: Record<string, string> = {
    bg: 'background',
    fg: 'foreground',
    dark_bg: 'dark_background',
    lighter_bg: 'lighter_background',
    dark_fg: 'dark_foreground',
    bright_fg: 'bright_foreground',
};

test('AC-O.54: the fixture has the 3 cases', () => {
    expect(fixture.cases.map(c => c.name)).toEqual([
        'P dark',
        'P light',
        'P with orange pinned',
    ]);
});

for (const c of fixture.cases) {
    test(`AC-O.54: previewRoles equals the colors.toml values for ${c.name}`, () => {
        const roles = previewRoles(c.palette, c.extended, c.lightMode);
        const byKey: Record<string, string> = {};
        for (const [role, value] of Object.entries(roles)) {
            byKey[TOML_KEY[role] ?? role] = value;
        }
        expect(Object.keys(c.expected).length).toBe(22);
        for (const [key, want] of Object.entries(c.expected)) {
            expect(byKey[key], key).toBe(want);
        }
    });
}

test('AC-O.54: values for palette P in dark mode', () => {
    const [dark] = fixture.cases;
    const r = previewRoles(dark.palette, dark.extended, false);
    expect(r.selection).toBe('#262a3c');
    expect(r.lighter_bg).toBe('#262a3c');
    expect(r.dark_bg).toBe('#0b0e1d');
    expect(r.dark_fg).toBe('#a3a7b4');
    expect(r.bright_fg).toBe('#e3e6f4');
    expect(r.orange).toBe('#f46f8e');
    expect(r.cursorline).toBe('#373b4e');
    expect(r.punct).toBe('#74788b');
});

test('AC-O.54: selection in light mode, and the pinned orange', () => {
    const [dark, light, pinned] = fixture.cases;
    expect(previewRoles(light.palette, light.extended, true).selection).toBe(
        '#0c0f20'
    );
    expect(previewRoles(dark.palette, dark.extended, false).selection).toBe(
        '#262a3c'
    );
    expect(previewRoles(pinned.palette, pinned.extended, false).orange).toBe(
        '#ff8800'
    );
});

test('selected text reads on its fill in a light theme', () => {
    const palette = Array(16).fill('#1e66f5');
    palette[0] = '#eff1f5';
    palette[7] = '#4c4f69';
    const auto = resolveThemeColors(palette, {}, true);
    expect(auto.selection_background).toBe(auto.selection);
    expect(
        contrastRatio(auto.selection_foreground, auto.selection)
    ).toBeGreaterThan(4.5);

    const pinned = resolveThemeColors(palette, {selection: '#1e66f5'}, true);
    expect(pinned.selection_foreground).toBe('#eff1f5');
});

test.each([
    ['dark fill', true, {selection_background: '#4c4f69'}],
    ['light text', true, {selection_foreground: '#ffffff'}],
    ['light fill', false, {selection_background: '#cdd6f4'}],
    ['dark text', false, {selection_foreground: '#11111b'}],
])('one app with a %s keeps readable selections', (_, light, override) => {
    const palette = Array(16).fill('#1e66f5');
    palette[0] = light ? '#eff1f5' : '#1e1e2e';
    palette[7] = light ? '#4c4f69' : '#cdd6f4';
    const v = resolveThemeColors(palette, {}, light, override);
    expect(v).toMatchObject(override);
    expect(
        contrastRatio(v.selection_foreground, v.selection_background)
    ).toBeGreaterThan(4.5);
});

test('an app fill gets the bright foreground after a pinned theme fill', () => {
    const palette = Array(16).fill('#818175');
    palette[0] = '#1a1a2f';
    const v = resolveThemeColors(palette, {selection: '#1e66f5'}, false, {
        selection_background: '#000080',
    });
    expect(v.selection_foreground).toBe(v.bright_fg);
});

test('matching app text preserves a pinned selection fill', () => {
    const palette = Array(16).fill('#4c4f69');
    palette[0] = '#eff1f5';
    const app = {selection_foreground: '#ffffff', selection: '#000080'};
    expect(resolveThemeColors(palette, {}, true, app)).toMatchObject(app);
});

test('AC-O.54: a non-default selection pair is used as it is', () => {
    const [dark] = fixture.cases;
    const ext = {...dark.extended, selection_background: '#123456'};
    expect(previewRoles(dark.palette, ext, false).selection).toBe('#123456');
    expect(previewRoles(dark.palette, ext, true).selection).toBe('#123456');
});

test('darken and lighten use the Go operation order', () => {
    expect(darkenRGB('#0e1226', 75)).toBe('#0b0e1d');
    expect(lightenRGB('#d9def0', 25)).toBe('#e3e6f4');
    expect(mixColors('#0e1226', '#d9def0', 0.2)).toBe('#373b4e');
});
