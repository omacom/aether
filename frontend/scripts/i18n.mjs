#!/usr/bin/env node
// Keeps the translation catalogs in step with the source.
//
//   npm run i18n         write locales/en.json, remove stale strings, report
//   npm run i18n:check   fail when en.json or a catalog is out of step
//
// en.json lists every string the source passes to t(), tc(), tn() and N_(). Each
// other catalog maps those English strings to translations. See
// docs/translations.md.
import {readdirSync, readFileSync, writeFileSync, statSync} from 'node:fs';
import {join, relative, dirname} from 'node:path';
import {fileURLToPath} from 'node:url';
import {pluralCategoriesOf} from '../src/lib/i18n/plural.ts';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
export const SOURCE_DIR = join(root, 'src');
export const LOCALES_DIR = join(root, 'src', 'lib', 'i18n', 'locales');

/** Every .svelte and .ts file under dir, with its text. */
export function readSources(dir = SOURCE_DIR) {
    const files = [];
    const walk = current => {
        for (const name of readdirSync(current)) {
            const path = join(current, name);
            if (statSync(path).isDirectory()) walk(path);
            else if (/\.(svelte|ts)$/.test(name) && !name.endsWith('.d.ts'))
                files.push({path, text: readFileSync(path, 'utf8')});
        }
    };
    walk(dir);
    return files.sort((a, b) => a.path.localeCompare(b.path));
}

function skipSpace(text, i) {
    while (i < text.length && /\s/.test(text[i])) i++;
    return i;
}

// Reads a JS string literal at i. Returns {value, end} or {error}.
function readLiteral(text, i) {
    const quote = text[i];
    if (quote !== "'" && quote !== '"' && quote !== '`') return null;
    let value = '';
    let j = i + 1;
    while (j < text.length) {
        const c = text[j];
        if (c === quote) return {value, end: j + 1};
        if (quote === '`' && c === '$' && text[j + 1] === '{')
            return {error: 'a template literal with ${} is not a static key'};
        if (c === '\\') {
            const next = text[j + 1];
            const simple = {n: '\n', t: '\t', r: '\r', 0: '\0'};
            if (next in simple) {
                value += simple[next];
                j += 2;
            } else if (next === 'u' && text[j + 2] === '{') {
                const close = text.indexOf('}', j);
                value += String.fromCodePoint(
                    parseInt(text.slice(j + 3, close), 16)
                );
                j = close + 1;
            } else if (next === 'u') {
                value += String.fromCharCode(
                    parseInt(text.slice(j + 2, j + 6), 16)
                );
                j += 6;
            } else if (next === 'x') {
                value += String.fromCharCode(
                    parseInt(text.slice(j + 2, j + 4), 16)
                );
                j += 4;
            } else if (next === '\n') {
                j += 2;
            } else {
                value += next;
                j += 2;
            }
            continue;
        }
        if (c === '\n' && quote !== '`')
            return {error: 'unterminated string literal'};
        value += c;
        j++;
    }
    return {error: 'unterminated string literal'};
}

const CALL = /(?<![\w$.])(tn|tc|t|N_)\(/g;

/**
 * The strings one file passes to t(), tc(), tn() and N_(). A call whose first
 * argument is not a string literal, such as t(label), is not a key.
 */
export function extractFromText(text, file = '') {
    const strings = [];
    const errors = [];
    const lineOf = index => text.slice(0, index).split('\n').length;
    for (const match of text.matchAll(CALL)) {
        const fn = match[1];
        let i = skipSpace(text, match.index + match[0].length);
        const first = readLiteral(text, i);
        if (!first) continue;
        const where = `${file}:${lineOf(match.index)}`;
        if (first.error) {
            errors.push(`${where}: ${fn}(): ${first.error}`);
            continue;
        }
        i = skipSpace(text, first.end);
        if (fn === 'tc') {
            const second =
                text[i] === ','
                    ? readLiteral(text, skipSpace(text, i + 1))
                    : null;
            if (!second || second.error) {
                errors.push(`${where}: tc(): give the context and the text`);
                continue;
            }
            strings.push({
                kind: 'plain',
                key: `${first.value}|${second.value}`,
                value: second.value,
                where,
            });
            continue;
        }
        if (fn !== 'tn') {
            if (text[i] !== ',' && text[i] !== ')') {
                errors.push(`${where}: ${fn}(): pass 1 string literal`);
                continue;
            }
            strings.push({kind: 'plain', key: first.value, where});
            continue;
        }
        if (text[i] !== ',') {
            errors.push(`${where}: tn(): give the 1 and the other form`);
            continue;
        }
        const second = readLiteral(text, skipSpace(text, i + 1));
        if (!second || second.error) {
            errors.push(`${where}: tn(): the other form is not a literal`);
            continue;
        }
        strings.push({
            kind: 'plural',
            key: second.value,
            one: first.value,
            where,
        });
    }
    return {strings, errors};
}

/** The English catalog of the source, sorted by key, and its errors. */
export function buildEnglishCatalog(files = readSources()) {
    const found = new Map();
    const errors = [];
    for (const {path, text} of files) {
        const result = extractFromText(text, relative(root, path));
        errors.push(...result.errors);
        for (const s of result.strings) {
            if (s.key.trim() === '') {
                errors.push(`${s.where}: empty string`);
                continue;
            }
            const value =
                s.kind === 'plain'
                    ? (s.value ?? s.key)
                    : {one: s.one, other: s.key};
            const known = found.get(s.key);
            if (
                known &&
                JSON.stringify(known.value) !== JSON.stringify(value)
            ) {
                errors.push(
                    `${s.where}: "${s.key}" is also used at ${known.where} with other forms`
                );
                continue;
            }
            if (!known) found.set(s.key, {value, where: s.where});
        }
    }
    const catalog = {};
    for (const key of [...found.keys()].sort())
        catalog[key] = found.get(key).value;
    return {catalog, errors};
}

const PLACEHOLDER = /\{(\w+)\}/g;

function placeholders(text) {
    return new Set([...text.matchAll(PLACEHOLDER)].map(m => m[1]));
}

function sameSet(a, b) {
    return a.size === b.size && [...a].every(x => b.has(x));
}

/** The errors of 1 translation catalog against the English catalog. */
export function checkCatalog(code, catalog, english) {
    const errors = [];
    // Every plural entry has an "other" form, as in the Omarchy catalogs.
    const categories = [...new Set([...pluralCategoriesOf(code), 'other'])];
    for (const [key, value] of Object.entries(catalog)) {
        const source = english[key];
        if (source === undefined) {
            errors.push(`${code}: "${key}" is not in en.json`);
            continue;
        }
        if (typeof source === 'string') {
            if (typeof value !== 'string') {
                errors.push(`${code}: "${key}" must be a string`);
            } else if (!sameSet(placeholders(value), placeholders(source))) {
                errors.push(`${code}: "${key}" has other placeholders`);
            }
            continue;
        }
        const wanted = new Set([
            ...placeholders(source.one),
            ...placeholders(source.other),
        ]);
        if (typeof value === 'string') {
            if (!sameSet(placeholders(value), wanted))
                errors.push(`${code}: "${key}" has other placeholders`);
            continue;
        }
        if (typeof value !== 'object' || value === null) {
            errors.push(`${code}: "${key}" must be a string or plural forms`);
            continue;
        }
        for (const category of categories) {
            if (typeof value[category] !== 'string' || value[category] === '')
                errors.push(`${code}: "${key}" has no "${category}" form`);
        }
        for (const [category, form] of Object.entries(value)) {
            if (typeof form !== 'string') continue;
            const found = placeholders(form);
            const allowed = [...found].every(p => wanted.has(p));
            const complete = category !== 'other' || sameSet(found, wanted);
            if (!allowed || !complete)
                errors.push(
                    `${code}: "${key}" form "${category}" has other placeholders`
                );
        }
    }
    return errors;
}

/** The translation catalogs on disk, keyed by language code. */
export function readCatalogs(dir = LOCALES_DIR) {
    const catalogs = {};
    for (const name of readdirSync(dir).sort()) {
        if (!name.endsWith('.json') || name === 'en.json') continue;
        catalogs[name.slice(0, -5)] = JSON.parse(
            readFileSync(join(dir, name), 'utf8')
        );
    }
    return catalogs;
}

function serialize(catalog) {
    return JSON.stringify(catalog, null, 2) + '\n';
}

function main() {
    const check = process.argv.includes('--check');
    const {catalog: english, errors} = buildEnglishCatalog();
    const englishPath = join(LOCALES_DIR, 'en.json');
    const catalogs = readCatalogs();
    const keys = Object.keys(english);

    let current = '';
    try {
        current = readFileSync(englishPath, 'utf8');
    } catch {}
    if (current !== serialize(english)) {
        if (check) errors.push('en.json is out of step with the source');
        else writeFileSync(englishPath, serialize(english));
    }

    const report = [];
    for (const [code, catalog] of Object.entries(catalogs)) {
        const kept = {};
        for (const key of keys) if (key in catalog) kept[key] = catalog[key];
        const stale = Object.keys(catalog).filter(key => !(key in english));
        if (stale.length && check) {
            errors.push(`${code}: ${stale.length} strings are not in en.json`);
        } else if (stale.length || serialize(kept) !== serialize(catalog)) {
            if (!check)
                writeFileSync(
                    join(LOCALES_DIR, `${code}.json`),
                    serialize(kept)
                );
        }
        errors.push(...checkCatalog(code, check ? catalog : kept, english));
        const missing = keys.filter(key => !(key in kept)).length;
        report.push(
            `${code.padEnd(6)} ${keys.length - missing}/${keys.length}`
        );
    }

    console.log(`${keys.length} strings in en.json`);
    if (report.length) console.log(report.join('\n'));
    if (errors.length) {
        console.error(errors.join('\n'));
        console.error(
            check ? 'Run `npm run i18n` and fix the errors.' : 'Fix the errors.'
        );
        process.exit(1);
    }
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1])
    main();
