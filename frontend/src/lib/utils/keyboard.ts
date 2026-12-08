type ShortcutHandler = () => void;

const shortcuts: Map<string, ShortcutHandler> = new Map();

function keyToString(e: KeyboardEvent): string {
    const parts: string[] = [];
    if (e.ctrlKey || e.metaKey) parts.push('ctrl');
    if (e.shiftKey) parts.push('shift');
    if (e.altKey) parts.push('alt');
    parts.push(e.key.toLowerCase());
    return parts.join('+');
}

export function registerShortcut(combo: string, handler: ShortcutHandler) {
    shortcuts.set(combo.toLowerCase(), handler);
}

export function initKeyboardShortcuts(): () => void {
    const onKey = (e: KeyboardEvent) => {
        const target = e.target as HTMLElement;
        if (
            target.tagName === 'INPUT' ||
            target.tagName === 'TEXTAREA' ||
            target.isContentEditable
        ) {
            const passthrough =
                (e.ctrlKey || e.metaKey) && (e.key === 's' || e.key === 'Enter');
            if (e.key !== 'Escape' && !passthrough) return;
        }

        const key = keyToString(e);
        const handler = shortcuts.get(key);
        if (handler) {
            e.preventDefault();
            handler();
        }
    };
    document.addEventListener('keydown', onKey);
    return () => {
        document.removeEventListener('keydown', onKey);
        shortcuts.clear();
    };
}

export function onActivate(handler: () => void) {
    return (e: KeyboardEvent) => {
        if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            handler();
        }
    };
}
