// The one polite live region of the editor. ThemeEditor renders it.
let message = $state('');

export function getAnnouncement(): string {
    return message;
}

export function announce(text: string): void {
    // The same text twice in a row is read twice.
    message = message === text ? text + '\u00a0' : text;
}
