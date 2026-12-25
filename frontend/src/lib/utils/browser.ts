export async function openURL(url: string): Promise<void> {
    try {
        const {Browser} = await import('@wailsio/runtime');
        await Browser.OpenURL(url);
    } catch {}
}

export function prefersReducedMotion(): boolean {
    try {
        return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    } catch {
        return false;
    }
}
