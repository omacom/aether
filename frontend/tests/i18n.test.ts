import {afterEach, describe, expect, test} from 'vitest';
import {readdirSync, readFileSync} from 'node:fs';
import {join} from 'node:path';
import {
    formatNumber,
    getLanguage,
    isRightToLeft,
    setLanguage,
    splitAt,
    t,
    tc,
    tn,
} from '../src/lib/i18n/i18n.svelte';
import {LANGUAGES} from '../src/lib/i18n/languages';
import {pluralCategory, pluralCategoriesOf} from '../src/lib/i18n/plural';
import {
    LOCALES_DIR,
    buildEnglishCatalog,
    checkCatalog,
    extractFromText,
    readCatalogs,
} from '../scripts/i18n.mjs';

type Catalog = Record<string, string | Record<string, string>>;

const english = JSON.parse(
    readFileSync(join(LOCALES_DIR, 'en.json'), 'utf8')
) as Catalog;
const catalogs = readCatalogs() as Record<string, Catalog>;

afterEach(async () => {
    await setLanguage('en');
});

describe('t and tn in English', () => {
    test('t returns the English text with its placeholders filled', () => {
        expect(t('Save')).toBe('Save');
        expect(t('Saved: {name}', {name: 'Dusk'})).toBe('Saved: Dusk');
        expect(t('{a} of {b}', {a: 3})).toBe('3 of {b}');
    });

    test('tn picks the English form and fills the count', () => {
        expect(tn('{count} color', '{count} colors', 1)).toBe('1 color');
        expect(tn('{count} color', '{count} colors', 0)).toBe('0 colors');
        expect(tn('{count} color', '{count} colors', 2)).toBe('2 colors');
        expect(tn('{count} color', '{count} colors', 1234)).toBe(
            '1,234 colors'
        );
    });

    test('splitAt returns the text around a placeholder', () => {
        expect(splitAt('Run {command} now.', '{command}')).toEqual([
            'Run ',
            ' now.',
        ]);
        expect(splitAt('No placeholder', '{command}')).toEqual([
            'No placeholder',
            '',
        ]);
    });
});

describe('setLanguage', () => {
    // A string that every catalog translates, so the test does not depend on
    // one wording.
    const key = Object.keys(english).find(
        k =>
            typeof english[k] === 'string' &&
            Object.values(catalogs).every(c => typeof c[k] === 'string')
    );

    test('a catalog translates its strings', async () => {
        expect(key).toBeDefined();
        await setLanguage('da');
        expect(getLanguage()).toBe('da');
        expect(t(key!)).toBe(catalogs.da[key!]);
        expect(document.documentElement.lang).toBe('da');
        expect(document.documentElement.dir).toBe('ltr');
    });

    test('tc translates a word by its context', async () => {
        expect(tc('image editor section', 'Light')).toBe('Light');
        await setLanguage('de');
        expect(tc('image editor section', 'Light')).toBe(
            catalogs.de['image editor section|Light']
        );
        expect(tc('image editor section', 'Light')).not.toBe(t('Light'));
    });

    test('a right-to-left language sets dir="rtl"', async () => {
        await setLanguage('ar');
        expect(isRightToLeft()).toBe(true);
        expect(document.documentElement.dir).toBe('rtl');
        await setLanguage('en');
        expect(document.documentElement.dir).toBe('ltr');
    });

    test('an unknown code is English', async () => {
        await setLanguage('xx');
        expect(getLanguage()).toBe('en');
        expect(t('Save')).toBe('Save');
    });

    test('a string that a catalog does not have shows in English', async () => {
        await setLanguage('de');
        expect(t('A string that no catalog has')).toBe(
            'A string that no catalog has'
        );
    });

    test('numbers take the digits of the language', async () => {
        await setLanguage('bn');
        expect(formatNumber(12)).toBe('১২');
        await setLanguage('fa');
        expect(formatNumber(3)).toBe('۳');
        await setLanguage('de');
        expect(formatNumber(1.5)).toBe('1,5');
    });

    test('a counted string uses the plural rules of the language', async () => {
        const counted = Object.keys(english).find(
            k => typeof english[k] === 'object' && k.includes('{count}')
        );
        if (!counted) return;
        const forms = catalogs.ru[counted] as Record<string, string>;
        await setLanguage('ru');
        const one = english[counted] as Record<string, string>;
        expect(tn(one.one, counted, 21)).toBe(
            forms.one.replace('{count}', '21')
        );
        expect(tn(one.one, counted, 3)).toBe(forms.few.replace('{count}', '3'));
        expect(tn(one.one, counted, 11)).toBe(
            forms.many.replace('{count}', '11')
        );
    });
});

describe('plural rules', () => {
    test('match the Omarchy rules', () => {
        expect(pluralCategory('en', 1)).toBe('one');
        expect(pluralCategory('en', 0)).toBe('other');
        expect(pluralCategory('fr', 0)).toBe('one');
        expect(pluralCategory('ja', 1)).toBe('other');
        expect(pluralCategory('ru', 22)).toBe('few');
        expect(pluralCategory('ru', 12)).toBe('many');
        expect(pluralCategory('pl', 5)).toBe('many');
        expect(pluralCategory('ar', 0)).toBe('zero');
        expect(pluralCategory('ar', 105)).toBe('few');
        expect(pluralCategory('ar', 111)).toBe('many');
        expect(pluralCategory('ga', 7)).toBe('many');
        expect(pluralCategory('lv', 10)).toBe('zero');
        expect(pluralCategory('ro', 15)).toBe('few');
        expect(pluralCategory('sl', 102)).toBe('two');
    });

    test('list the forms a language needs', () => {
        expect(pluralCategoriesOf('ja')).toEqual(['other']);
        expect(pluralCategoriesOf('en')).toEqual(['one', 'other']);
        expect(pluralCategoriesOf('ru')).toEqual(['one', 'few', 'many']);
        expect(pluralCategoriesOf('ar')).toEqual([
            'zero',
            'one',
            'two',
            'few',
            'many',
            'other',
        ]);
    });
});

describe('extraction', () => {
    test('finds literal keys and plural forms', () => {
        const {strings, errors} = extractFromText(
            `t('Save'); tn("{count} file", '{count} files', n); N_(\`Black\`); t(label); x.t('No'); tc('section', 'Light');`
        );
        expect(errors).toEqual([]);
        expect(strings.map(s => s.key)).toEqual([
            'Save',
            '{count} files',
            'Black',
            'section|Light',
        ]);
    });

    test('rejects keys that are not static', () => {
        const {errors} = extractFromText("t(`Saved ${name}`); t('a' + b);");
        expect(errors).toHaveLength(2);
    });
});

describe('catalogs', () => {
    test('en.json lists exactly the strings of the source', () => {
        const {catalog, errors} = buildEnglishCatalog();
        expect(errors).toEqual([]);
        expect(english).toEqual(catalog);
    });

    test('every Omarchy language has a catalog', () => {
        const files = readdirSync(LOCALES_DIR)
            .filter(name => name.endsWith('.json'))
            .map(name => name.slice(0, -5))
            .sort();
        expect(files).toEqual(Object.keys(LANGUAGES).sort());
    });

    test.each(Object.keys(catalogs))(
        '%s translates only en.json strings, with the same placeholders',
        code => {
            expect(checkCatalog(code, catalogs[code], english)).toEqual([]);
        }
    );
});
