export type PluralCategory = 'zero' | 'one' | 'two' | 'few' | 'many' | 'other';

const ONLY_OTHER = new Set([
    'ja',
    'ko',
    'zh-CN',
    'zh-TW',
    'th',
    'vi',
    'id',
    'ms',
]);
const ZERO_OR_ONE = new Set(['hi', 'bn', 'fa', 'si']);

/**
 * The CLDR cardinal plural category of a whole count in an Omarchy language.
 * These are the same rules as Omarchy's `default/i18n/plural.jq`, so Aether
 * picks the same form as the rest of the desktop.
 */
export function pluralCategory(code: string, count: number): PluralCategory {
    const n = Math.floor(Math.abs(count));
    const n10 = n % 10;
    const n100 = n % 100;
    const millions = n !== 0 && n % 1_000_000 === 0;
    const teens = n100 >= 12 && n100 <= 14;

    if (ONLY_OTHER.has(code)) return 'other';
    if (ZERO_OR_ONE.has(code)) return n <= 1 ? 'one' : 'other';
    switch (code) {
        case 'fr':
        case 'pt-BR':
            return n <= 1 ? 'one' : millions ? 'many' : 'other';
        case 'ca':
        case 'es-MX':
        case 'it':
        case 'pt':
            return n === 1 ? 'one' : millions ? 'many' : 'other';
        case 'fil':
            return n10 === 4 || n10 === 6 || n10 === 9 ? 'other' : 'one';
        case 'is':
            return n10 === 1 && n100 !== 11 ? 'one' : 'other';
        case 'cs':
        case 'sk':
            return n === 1 ? 'one' : n >= 2 && n <= 4 ? 'few' : 'other';
        case 'pl':
            if (n === 1) return 'one';
            return n10 >= 2 && n10 <= 4 && !teens ? 'few' : 'many';
        case 'ru':
        case 'uk':
            if (n10 === 1 && n100 !== 11) return 'one';
            return n10 >= 2 && n10 <= 4 && !teens ? 'few' : 'many';
        case 'hr':
        case 'sr':
            if (n10 === 1 && n100 !== 11) return 'one';
            return n10 >= 2 && n10 <= 4 && !teens ? 'few' : 'other';
        case 'sl':
            if (n100 === 1) return 'one';
            if (n100 === 2) return 'two';
            return n100 >= 3 && n100 <= 4 ? 'few' : 'other';
        case 'lt':
            if (n100 >= 11 && n100 <= 19) return 'other';
            if (n10 === 1) return 'one';
            return n10 >= 2 ? 'few' : 'other';
        case 'lv':
            if (n10 === 0 || (n100 >= 11 && n100 <= 19)) return 'zero';
            return n10 === 1 ? 'one' : 'other';
        case 'ro':
            if (n === 1) return 'one';
            return n === 0 || (n100 >= 1 && n100 <= 19) ? 'few' : 'other';
        case 'ar':
            if (n === 0) return 'zero';
            if (n === 1) return 'one';
            if (n === 2) return 'two';
            if (n100 >= 3 && n100 <= 10) return 'few';
            return n100 >= 11 ? 'many' : 'other';
        case 'he':
            return n === 1 ? 'one' : n === 2 ? 'two' : 'other';
        case 'ga':
            if (n === 1) return 'one';
            if (n === 2) return 'two';
            if (n >= 3 && n <= 6) return 'few';
            return n >= 7 && n <= 10 ? 'many' : 'other';
        default:
            return n === 1 ? 'one' : 'other';
    }
}

/** The plural categories a translation of a counted string must give. */
export function pluralCategoriesOf(code: string): PluralCategory[] {
    const found = new Set<PluralCategory>();
    for (let n = 0; n <= 200; n++) found.add(pluralCategory(code, n));
    found.add(pluralCategory(code, 1_000_000));
    const order: PluralCategory[] = [
        'zero',
        'one',
        'two',
        'few',
        'many',
        'other',
    ];
    return order.filter(category => found.has(category));
}
