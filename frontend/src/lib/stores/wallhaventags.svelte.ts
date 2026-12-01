// The Wallhaven tags of the wallpapers that the user selected. Decision 009.
// The method runs 1 time for each ID in a session. A failure caches an empty
// list and shows no message.
let tags = $state<Record<string, string[]>>({});
const started = new Set<string>();

export function getCachedWallhavenTags(id: string): string[] {
    return tags[id] ?? [];
}

export async function loadWallhavenTags(id: string): Promise<void> {
    if (!id || started.has(id)) return;
    started.add(id);
    let names: string[] = [];
    try {
        const {GetWallhavenTags} = await import('../../../wailsjs/go/main/App');
        names = (await GetWallhavenTags(id)) ?? [];
    } catch (err) {
        console.warn(`Wallhaven tags failed for ${id}:`, err);
    }
    tags = {...tags, [id]: names};
}

export function resetWallhavenTags(): void {
    tags = {};
    started.clear();
}
