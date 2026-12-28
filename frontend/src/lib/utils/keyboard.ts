/**
 * Global keyboard shortcut handler.
 * Registers shortcuts once and dispatches to callbacks.
 */

type ShortcutHandler = () => void;

const shortcuts: Map<string, ShortcutHandler> = new Map();

function keyToString(e: KeyboardEvent): string {
    const parts: string[] = [];
    if (e.ctrlKey) parts.push('ctrl');
    if (e.shiftKey) parts.push('shift');
    if (e.altKey) parts.push('alt');
    parts.push(e.key.toLowerCase());
    return parts.join('+');
}

export function registerShortcut(combo: string, handler: ShortcutHandler) {
    shortcuts.set(combo.toLowerCase(), handler);
}

export function initKeyboardShortcuts() {
    document.addEventListener('keydown', (e: KeyboardEvent) => {
        // metaKey is the Super key, which belongs to the compositor.
        if (e.metaKey) return;

        // Don't intercept when typing in inputs
        const target = e.target as HTMLElement;
        // A slider holds no text: Ctrl shortcuts such as undo work on it.
        const slider = (target as HTMLInputElement).type === 'range';
        if (
            (target.tagName === 'INPUT' && !(slider && e.ctrlKey)) ||
            target.tagName === 'TEXTAREA' ||
            target.isContentEditable
        ) {
            // Allow Escape even in inputs
            if (e.key !== 'Escape') return;
        }

        const key = keyToString(e);
        const handler = shortcuts.get(key);
        if (handler) {
            e.preventDefault();
            handler();
        }
    });
}

// Helper for role=button divs/spans: turn Enter and Space into a click,
// matching native button behaviour. Use on `onkeydown=`.
export function onActivate(handler: () => void) {
    return (e: KeyboardEvent) => {
        if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            handler();
        }
    };
}
