export async function openURL(url: string): Promise<void> {
    try {
        const {Browser} = await import('@wailsio/runtime');
        await Browser.OpenURL(url);
    } catch {}
}

// WebKitGTK denies navigator.clipboard.readText in the app window, so the text
// comes from the Wails runtime.
export async function readClipboardText(): Promise<string> {
    const {Clipboard} = await import('@wailsio/runtime');
    return Clipboard.Text();
}

export function prefersReducedMotion(): boolean {
    try {
        return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    } catch {
        return false;
    }
}
