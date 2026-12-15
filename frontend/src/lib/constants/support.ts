import {t} from '$lib/i18n/i18n.svelte';

// Go builds the English lines of the blocking message
// (omarchy.SupportMessage), and the CLI prints them. The window builds the
// same lines from the state, so they show in the Omarchy language.
export const UPDATE_COMMAND = 'omarchy-update';

/** The English lines of the `unreadable` state, as Go writes them. */
export const UNREADABLE_LINES: readonly string[] = [
    'Aether needs Omarchy 4.5 or later',
    'Aether cannot read the Omarchy version.',
    `To update Omarchy, run ${UPDATE_COMMAND} in a terminal. Then start Aether again.`,
];

/**
 * The 3 lines of the blocking message for a support state, in the active
 * language. An unknown state keeps the lines that Go sent.
 */
export function supportLines(
    state: string,
    output: string,
    lines: readonly string[]
): string[] {
    const needs = t('Aether needs Omarchy 4.5 or later');
    const update = t(
        'To update Omarchy, run {command} in a terminal. Then start Aether again.',
        {command: UPDATE_COMMAND}
    );
    switch (state) {
        case 'old':
            return [
                needs,
                t('This system has Omarchy {version}.', {
                    version: output.trim(),
                }),
                update,
            ];
        case 'unreadable':
            return [
                needs,
                t('Aether cannot read the Omarchy version.'),
                update,
            ];
        case 'not-found':
            return [
                needs,
                t('Aether cannot find Omarchy on this system.'),
                t('Install Omarchy 4.5 or later. Then start Aether again.'),
            ];
        case 'unverified':
            return [
                needs,
                t(
                    'Aether cannot verify compatibility for the linked Omarchy checkout.'
                ),
                t(
                    'Make sure the linked Omarchy checkout is a 4.5 or later git checkout, or unlink it. Then start Aether again.'
                ),
            ];
    }
    return [...lines];
}
