// The open dialogs, so that a jump to something in the editor can leave none
// over it. `Modal` keeps the list.
const open = new Set<() => void>();

export function trackDialog(close: () => void): () => void {
    open.add(close);
    return () => open.delete(close);
}

export function closeDialogs(): void {
    for (const close of [...open]) close();
}
