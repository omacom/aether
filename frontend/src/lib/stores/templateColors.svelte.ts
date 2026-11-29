// One GetTemplateColors call for each session. The Targets strip, the status
// bar and the `Used for` block read the same result.

let colors = $state<Record<string, string[]>>({});
let loaded = $state<boolean>(false);
let pending: Promise<Record<string, string[]>> | null = null;

export function getTemplateColors(): Record<string, string[]> {
    return colors;
}

export function isTemplateColorsLoaded(): boolean {
    return loaded;
}

// Returns the cached result. A failed call is not cached, so the next caller
// tries again.
export function loadTemplateColors(): Promise<Record<string, string[]>> {
    if (loaded) return Promise.resolve(colors);
    if (pending) return pending;
    pending = (async () => {
        try {
            const {GetTemplateColors} = await import(
                '../../../wailsjs/go/main/App'
            );
            const result = await GetTemplateColors();
            colors = result || {};
            loaded = true;
        } catch {
            // Callers fall back to an empty map.
        }
        pending = null;
        return colors;
    })();
    return pending;
}

export function resetTemplateColors(): void {
    colors = {};
    loaded = false;
    pending = null;
}
