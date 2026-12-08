import {describe, expect, it} from 'vitest';
import fixtures from './fixtures/go-shift-audit.json';
import {
    ALL_KEYS,
    applyGroupShifts,
    auditPalette,
    hexToOKLab,
    isZeroShift,
    shiftHex,
    zeroShift,
    type AuditReport,
    type GroupShift,
} from '$lib/utils/oklab-shift';

type Fixture = {
    name: string;
    colors: Record<string, string>;
    audit: AuditReport;
    cases: {
        name: string;
        shifts: Record<string, Partial<GroupShift>>;
        locked: Record<string, boolean>;
        result: Record<string, string>;
        audit: AuditReport;
    }[];
};

const palettes = fixtures as unknown as Fixture[];

const shifts = (raw: Record<string, Partial<GroupShift>>) =>
    Object.fromEntries(
        Object.entries(raw).map(([k, v]) => [k, {...zeroShift(), ...v}])
    );

describe('applyGroupShifts mirrors internal/color/shift.go', () => {
    for (const p of palettes) {
        for (const c of p.cases) {
            it(`${p.name}: ${c.name}`, () => {
                expect(
                    applyGroupShifts(p.colors, shifts(c.shifts), c.locked)
                ).toEqual(c.result);
            });
        }
    }
});

describe('auditPalette mirrors internal/color/audit.go', () => {
    for (const p of palettes) {
        it(`${p.name}: base palette`, () => {
            expect(auditPalette(p.colors)).toEqual(p.audit);
        });
        for (const c of p.cases) {
            it(`${p.name}: ${c.name}`, () => {
                expect(auditPalette(c.result)).toEqual(c.audit);
            });
        }
    }
});

describe('shift semantics', () => {
    const cream = palettes.find(p => p.name === 'heavy-cream')!.colors;
    const snooze = palettes.find(p => p.name === 'infrared-snooze')!.colors;

    it('leaves colors untouched for zero shifts', () => {
        expect(isZeroShift(zeroShift())).toBe(true);
        expect(applyGroupShifts(cream, {all: zeroShift()})).toEqual(cream);
        expect(shiftHex('#ABCDEF', zeroShift())).toBe('#ABCDEF');
    });

    it('treats toward without amount as zero', () => {
        expect(isZeroShift({...zeroShift(), towardHex: '#ff0000'})).toBe(true);
        expect(isZeroShift({...zeroShift(), surfaceSpread: 0.2})).toBe(false);
    });

    it('surfaceSpread widens surface distance from background', () => {
        const out = applyGroupShifts(snooze, {
            surfaces: {...zeroShift(), surfaceSpread: 1},
        });
        const L = (hex: string) => hexToOKLab(hex).L;
        expect(out.background).toBe(snooze.background);
        const before = Math.abs(L(snooze.lighter_background) - L(snooze.background));
        const after = Math.abs(L(out.lighter_background) - L(out.background));
        expect(after).toBeGreaterThan(before * 1.7);
        expect(out.foreground).toBe(snooze.foreground);
    });

    it('surfaceSpread only applies for all and surfaces groups', () => {
        const out = applyGroupShifts(cream, {
            text: {...zeroShift(), surfaceSpread: 1},
        });
        for (const k of ['darker_background', 'dark_background', 'lighter_background'])
            expect(out[k]).toBe(cream[k]);
    });

    it('locked keys survive every group shift', () => {
        const locked = {foreground: true, red: true, darker_background: true};
        const out = applyGroupShifts(
            cream,
            {
                all: {...zeroShift(), lightness: -0.1, surfaceSpread: 0.5},
                text: {...zeroShift(), hueShift: 90},
                ansi: {...zeroShift(), chromaScale: -1},
            },
            locked
        );
        for (const k of Object.keys(locked)) expect(out[k]).toBe(cream[k]);
        expect(out.muted).not.toBe(cream.muted);
    });

    it('chromaScale -1 collapses ansi to neutrals', () => {
        const out = applyGroupShifts(snooze, {
            ansi: {...zeroShift(), chromaScale: -1},
        });
        const {A, B} = hexToOKLab(out.red);
        expect(Math.hypot(A, B)).toBeLessThan(0.004);
        expect(out.background).toBe(snooze.background);
    });

    it('covers all 27 canonical keys', () => {
        expect(ALL_KEYS).toHaveLength(27);
    });
});

describe('audit expectations on the real themes', () => {
    it('Heavy Cream foreground reaches AAA on cream', () => {
        const a = auditPalette(palettes[0].colors);
        expect(a.foregroundGrade).toBe('AAA');
        expect(a.surfaceSteps.map(s => s.from)).toEqual([
            'darker_background',
            'dark_background',
            'background',
        ]);
        expect(a.surfaceSteps.every(s => s.deltaL > 0)).toBe(true);
    });

    it('Infrared Snooze keeps no bluish keys', () => {
        const a = auditPalette(palettes[1].colors);
        expect(a.bluishKeys).toEqual([]);
        expect(a.foregroundLuminance).toBeLessThan(45);
    });

    it('skips same-base pairs such as red / bright_red', () => {
        const a = auditPalette({
            background: '#000000',
            foreground: '#ffffff',
            red: '#cc0000',
            bright_red: '#cc0101',
            magenta: '#cc0102',
        });
        const keys = a.closePairs.map(p => `${p.keyA}:${p.keyB}`);
        expect(keys).not.toContain('red:bright_red');
        expect(keys).toContain('red:magenta');
        expect(a.pass).toBe(false);
    });
});
