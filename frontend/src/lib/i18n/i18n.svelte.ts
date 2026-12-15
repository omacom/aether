/**
 * Aether follows the language picked under Omarchy's Setup > Region >
 * Language, live. The English text is the key of each string, as in the
 * Omarchy apps: an untranslated string shows in English. `t` translates a
 * string, `tc` a string in a context, `tn` a counted string, and `N_` marks a
 * string that `t` translates where it shows. `docs/translations.md` has examples.
 *
 * `npm run i18n` writes every string of the source to `locales/en.json` and
 * removes stale strings from the other catalogs. See `docs/translations.md`.
 */
import {LANGUAGES} from './languages';
import {pluralCategory, type PluralCategory} from './plural';

export type PluralForms = Partial<Record<PluralCategory, string>>;
export type Catalog = Record<string, string | PluralForms>;
export type Params = Record<string, string | number>;

interface Entry {
    value: string | PluralForms;
    /** The catalog the value came from. Its plural rules apply to the value. */
    language: string;
}

const loaders = import.meta.glob<Catalog>(
    ['./locales/*.json', '!./locales/en.json'],
    {import: 'default'}
);

let language = $state('en');
let entries = $state.raw<ReadonlyMap<string, Entry>>(new Map());
let numberFormat = new Intl.NumberFormat('en-US');
let loadId = 0;

/** The active Omarchy language code. */
export function getLanguage(): string {
    return language;
}

/** The locale Omarchy formats numbers and dates with in the active language. */
export function getFormatLocale(): string {
    return LANGUAGES[language]?.formatLocale ?? 'en-US';
}

/** True when the active language reads right to left. */
export function isRightToLeft(): boolean {
    return LANGUAGES[language]?.rtl === true;
}

/** Marks a string for extraction. Translate it with t() where it shows. */
export function N_<T extends string>(source: T): T {
    return source;
}

/** A number in the digits and separators of the active language. */
export function formatNumber(value: number): string {
    return numberFormat.format(value);
}

/**
 * The text before and after a placeholder, for a translation that wraps an
 * element such as a code or kbd element. Pass the placeholder with its braces.
 */
export function splitAt(text: string, placeholder: string): [string, string] {
    const at = text.indexOf(placeholder);
    if (at < 0) return [text, ''];
    return [text.slice(0, at), text.slice(at + placeholder.length)];
}

function fill(text: string, params?: Params): string {
    if (!params) return text;
    return text.replace(/\{(\w+)\}/g, (match, name: string) => {
        const value = params[name];
        if (value === undefined) return match;
        return typeof value === 'number' ? formatNumber(value) : value;
    });
}

/** The translation of an English string, with its placeholders filled. */
export function t(source: string, params?: Params): string {
    const value = entries.get(source)?.value;
    return fill(typeof value === 'string' ? value : source, params);
}

/** Separates the context from the English text in the key of tc(). */
export const CONTEXT_SEPARATOR = '|';

/**
 * The translation of an English string in a context, for a word with 2
 * meanings, such as Light (a theme mode) and Light (a section of the image
 * editor). The key is the context, `|`, and the English text.
 */
export function tc(context: string, source: string, params?: Params): string {
    const value = entries.get(context + CONTEXT_SEPARATOR + source)?.value;
    return fill(typeof value === 'string' ? value : source, params);
}

/**
 * The translation of a counted string. `other` is the key. `{count}` is
 * filled with the count, in the digits of the active language.
 */
export function tn(
    one: string,
    other: string,
    count: number,
    params?: Params
): string {
    const entry = entries.get(other);
    let text: string | undefined;
    if (typeof entry?.value === 'string') {
        text = entry.value;
    } else if (entry) {
        text =
            entry.value[pluralCategory(entry.language, count)] ??
            entry.value.other;
    }
    text ??= pluralCategory('en', count) === 'one' ? one : other;
    return fill(text, {...params, count});
}

function usable(value: unknown): value is string | PluralForms {
    if (typeof value === 'string') return value !== '';
    return (
        typeof value === 'object' &&
        value !== null &&
        typeof (value as PluralForms).other === 'string'
    );
}

/**
 * Switches to a language. The base catalog loads first and the regional
 * catalog over it (pt, then pt-BR), so a missing string falls back toward
 * English 1 step at a time. An unknown code is English.
 */
export async function setLanguage(code: string): Promise<void> {
    const id = ++loadId;
    const resolved = code in LANGUAGES ? code : 'en';
    const next = new Map<string, Entry>();
    const codes = [...new Set([resolved.split('-')[0], resolved])].filter(
        c => c !== 'en'
    );
    for (const c of codes) {
        const load = loaders[`./locales/${c}.json`];
        if (!load) continue;
        let catalog: Catalog;
        try {
            catalog = await load();
        } catch {
            continue;
        }
        for (const [key, value] of Object.entries(catalog)) {
            if (usable(value)) next.set(key, {value, language: c});
        }
    }
    if (id !== loadId) return;

    try {
        numberFormat = new Intl.NumberFormat(LANGUAGES[resolved].formatLocale);
    } catch {
        numberFormat = new Intl.NumberFormat('en-US');
    }
    language = resolved;
    entries = next;

    if (typeof document !== 'undefined') {
        document.documentElement.lang = resolved;
        document.documentElement.dir = LANGUAGES[resolved]?.rtl ? 'rtl' : 'ltr';
    }
}

/**
 * Loads the Omarchy language before the first screen shows, and switches
 * language each time Omarchy's changes. Without Wails, Aether stays English.
 */
export async function initI18n(): Promise<void> {
    try {
        const {GetLanguage} = await import('../../../wailsjs/go/main/App');
        await setLanguage(await GetLanguage());
    } catch {
        // English.
    }
    try {
        const {EventsOn} = await import('../../../wailsjs/runtime/runtime');
        EventsOn('language-changed', (code: string) => {
            void setLanguage(code);
        });
    } catch {
        // No live switch.
    }
}
