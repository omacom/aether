# Translations

Aether shows its interface in the language that you pick in Omarchy under **Setup > Region > Language**. Aether supports the 50 languages of Omarchy. When you change the language, Aether changes it live. You do not have to restart Aether.

```bash
omarchy language zh-CN
```

Aether reads the language code from `~/.config/omarchy/language`. When the file is missing or has an unknown code, Aether uses English.

## Catalogs

The catalogs are in `frontend/src/lib/i18n/locales/`. There is 1 JSON file for each Omarchy language code, for example `de.json`, `pt-BR.json` and `zh-CN.json`.

The key of each entry is the English text. The value is the translation:

```json
{
  "Apply theme": "Design anwenden",
  "Saved: {name}": "Gespeichert: {name}",
  "{count} wallpapers": {
    "one": "{count} Hintergrundbild",
    "other": "{count} Hintergrundbilder"
  }
}
```

`en.json` lists every string of the interface. A script makes it from the source. Do not edit `en.json`.

When a catalog has no translation for a string, Aether shows the English text. A regional catalog falls back to its base catalog first. For example, `pt-BR` falls back to `pt`, then to English.

## Improve a translation

1. Edit the value in `frontend/src/lib/i18n/locales/<code>.json`.
2. Keep each placeholder, such as `{name}` or `{count}`, as it is. Move it to the correct position for your language.
3. Keep brand names, key names and commands in English: Aether, Omarchy, Wallhaven, GitHub, `Ctrl+Z`, `omarchy-update`.
4. Run the checks:

   ```bash
   cd frontend
   npm run i18n:check
   npm test
   ```

## Counted strings

A counted string has 1 form for each plural category of the language. The categories are `zero`, `one`, `two`, `few`, `many` and `other`. Each entry needs `other` and each category that the language uses. The rules are the same as in Omarchy (`default/i18n/plural.jq`). `npm run i18n:check` names a missing form.

| Language | Forms |
| --- | --- |
| Japanese, Korean, Chinese, Thai, Vietnamese, Indonesian, Malay | `other` |
| Russian, Ukrainian, Polish | `one`, `few`, `many`, `other` |
| Arabic | `zero`, `one`, `two`, `few`, `many`, `other` |
| Most other languages | `one`, `other` |

## Add a string to the interface

Wrap each visible string in the frontend with a function from `$lib/i18n/i18n.svelte`:

```svelte
<script lang="ts">
    import {t, tn} from '$lib/i18n/i18n.svelte';
</script>

<button title={t('Close')}>{t('Apply theme')}</button>
<p>{t('Saved: {name}', {name})}</p>
<p>{tn('{count} wallpaper', '{count} wallpapers', count)}</p>
```

- Give `t` and `tn` 1 string literal as the first argument. The script finds the keys with a regular expression.
- Call `t` where the text shows: in markup, in `$derived`, or when an action runs. A value that `t` returns 1 time at start does not change when the language changes.
- Mark a label in a static list with `N_('Black')`. Then show it with `t(label)`.
- Give a word with 2 meanings a context: `tc('image editor section', 'Light')`. Its key in the catalogs is `image editor section|Light`.

Then update the catalogs:

```bash
cd frontend
npm run i18n
```

The command writes `en.json`, removes the strings that the source no longer uses from each catalog, and shows how many strings each catalog translates.

## Right-to-left languages

For Arabic, Persian, Hebrew and Urdu, Aether sets `dir="rtl"` on the page, and the layout mirrors. Use logical Tailwind classes in the interface, such as `ms-2`, `pe-3`, `start-0` and `text-start`. Keep `dir="ltr"` on surfaces that map to image or color coordinates, such as the wallpaper, the curves editor and the color picker.
