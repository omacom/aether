// One GetTemplateColors call for each session. `AppColorOverrides.svelte` reads
// the cached result.

let colors = $state<Record<string, string[]>>({});
let loaded = $state<boolean>(false);
let pending: Promise<Record<string, string[]>> | null = null;

// Returns the cached result. A failed call is not cached, so the next caller
// tries again.
export function loadTemplateColors(): Promise<Record<string, string[]>> {
    if (loaded) return Promise.resolve(colors);
    if (pending) return pending;
    pending = (async () => {
        try {
            const {GetTemplateColors} = await import(
                '../../../bindings/aether/app'
            );
            const result = await GetTemplateColors();
            colors = (result || {}) as Record<string, string[]>;
            loaded = true;
        } catch {
            // Callers fall back to an empty map.
        }
        pending = null;
        return colors;
    })();
    return pending;
}
