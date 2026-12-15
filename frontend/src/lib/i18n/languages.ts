/**
 * The languages Omarchy offers under Setup > Region > Language, from its
 * registry `default/i18n/locales.json`. `formatLocale` is the locale Omarchy
 * formats numbers with. `rtl` marks the languages that read right to left.
 * Each code other than `en` has a catalog in `locales/<code>.json`.
 */
export interface LanguageInfo {
    formatLocale: string;
    rtl?: boolean;
}

export const LANGUAGES: Readonly<Record<string, LanguageInfo>> = {
    ar: {formatLocale: 'ar-AE', rtl: true},
    bg: {formatLocale: 'bg-BG'},
    bn: {formatLocale: 'bn-BD'},
    ca: {formatLocale: 'ca-AD'},
    cs: {formatLocale: 'cs-CZ'},
    da: {formatLocale: 'da-DK'},
    de: {formatLocale: 'de-DE'},
    el: {formatLocale: 'el-GR'},
    en: {formatLocale: 'en-US'},
    'es-MX': {formatLocale: 'es-MX'},
    et: {formatLocale: 'et-EE'},
    fa: {formatLocale: 'fa-IR', rtl: true},
    fi: {formatLocale: 'fi-FI'},
    fil: {formatLocale: 'fil-PH'},
    fr: {formatLocale: 'fr-FR'},
    ga: {formatLocale: 'ga-IE'},
    he: {formatLocale: 'he-IL', rtl: true},
    hi: {formatLocale: 'hi-IN'},
    hr: {formatLocale: 'hr-HR'},
    hu: {formatLocale: 'hu-HU'},
    id: {formatLocale: 'id-ID'},
    is: {formatLocale: 'is-IS'},
    it: {formatLocale: 'it-IT'},
    ja: {formatLocale: 'ja-JP'},
    ko: {formatLocale: 'ko-KR'},
    lt: {formatLocale: 'lt-LT'},
    lv: {formatLocale: 'lv-LV'},
    ms: {formatLocale: 'ms-MY'},
    nl: {formatLocale: 'nl-NL'},
    no: {formatLocale: 'nb-NO'},
    pl: {formatLocale: 'pl-PL'},
    pt: {formatLocale: 'pt-PT'},
    'pt-BR': {formatLocale: 'pt-BR'},
    ro: {formatLocale: 'ro-RO'},
    ru: {formatLocale: 'ru-RU'},
    si: {formatLocale: 'si-LK'},
    sk: {formatLocale: 'sk-SK'},
    sl: {formatLocale: 'sl-SI'},
    sr: {formatLocale: 'sr-RS'},
    sv: {formatLocale: 'sv-SE'},
    sw: {formatLocale: 'sw-TZ'},
    ta: {formatLocale: 'ta-LK'},
    th: {formatLocale: 'th-TH'},
    tr: {formatLocale: 'tr-TR'},
    uk: {formatLocale: 'uk-UA'},
    ur: {formatLocale: 'ur-PK', rtl: true},
    uz: {formatLocale: 'uz-UZ'},
    vi: {formatLocale: 'vi-VN'},
    'zh-CN': {formatLocale: 'zh-CN'},
    'zh-TW': {formatLocale: 'zh-TW'},
};
