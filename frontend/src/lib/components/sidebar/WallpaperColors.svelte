<script lang="ts">
    import {addVariant, errorText, getActiveWallpaper, getLockedKeys, getMode, setColor, endGesture} from '$lib/stores/editor.svelte';
    import {getSelectedKey, showToast} from '$lib/stores/ui.svelte';
    import {keyLabel} from '$lib/constants/palette-keys';
    import Icon from '$lib/components/shared/Icon.svelte';
    import {ExtractPalette, GetDominantColors} from '../../../../wailsjs/go/main/App';

    const MODE_GROUPS: {label: string; modes: string[]}[] = [
        {label: 'Balanced', modes: ['normal', 'muted', 'pastel', 'material', 'bright', 'colorful']},
        {label: 'Harmony', modes: ['monochromatic', 'analogous', 'complementary', 'split-complementary', 'triadic', 'tetradic']},
        {label: 'Mood', modes: ['earthtone', 'forest', 'ocean', 'sunset', 'fire', 'midnight', 'aurora', 'neon', 'vaporwave']},
        {label: 'Practical', modes: ['high-contrast', 'duotone']},
    ];
    const title = (m: string) => m.charAt(0).toUpperCase() + m.slice(1).replace(/-/g, ' ');

    type Dominant = {hex: string; weight: number};

    let wallpaper = $derived(getActiveWallpaper());
    let fileName = $derived(wallpaper.split('/').pop() ?? '');
    let key = $derived(getSelectedKey());
    let locked = $derived(!!getLockedKeys()[key]);
    let dominant = $state<Dominant[]>([]);
    let extractMode = $state('normal');
    let extracting = $state(false);
    const cache = new Map<string, Dominant[]>();

    $effect(() => {
        const path = wallpaper;
        if (!path) {
            dominant = [];
            return;
        }
        const hit = cache.get(path);
        if (hit) {
            dominant = hit;
            return;
        }
        let stale = false;
        dominant = [];
        GetDominantColors(path)
            .then(list => {
                const next = (list ?? []).map(c => ({hex: c.hex.toLowerCase(), weight: c.weight}));
                cache.set(path, next);
                if (!stale) dominant = next;
            })
            .catch(() => {});
        return () => (stale = true);
    });

    function use(hex: string) {
        if (locked) return;
        setColor(key, hex);
        endGesture();
    }

    async function extract() {
        if (!wallpaper || extracting) return;
        extracting = true;
        const mode = getMode();
        try {
            const colors = await ExtractPalette(wallpaper, extractMode, mode === 'light');
            const name = addVariant(`Wall · ${title(extractMode)}`, mode, colors);
            showToast(`Added variant ${name}`);
        } catch (e) {
            showToast(`Extract failed: ${errorText(e)}`);
        } finally {
            extracting = false;
        }
    }
</script>

{#if wallpaper}
    <section class="border-border flex flex-col gap-2 border-t pt-3.5" aria-label="From wallpaper" data-wallpaper-colors>
        <div class="flex items-baseline justify-between gap-2">
            <span class="text-fg-dimmed flex items-center gap-1.5 text-[10px] font-semibold uppercase tracking-[0.14em]">From wallpaper</span>
            <span class="text-fg-dimmed truncate font-mono text-[10px]" title={wallpaper}>{fileName}</span>
        </div>

        <div class="flex h-7 w-full" role="group" aria-label="Dominant colors">
            {#each dominant as c (c.hex)}
                <button
                    type="button"
                    class="h-full min-w-[10px] transition-transform hover:-translate-y-px disabled:cursor-not-allowed"
                    style:flex={Math.max(c.weight, 4)}
                    style:background-color={c.hex}
                    onclick={() => use(c.hex)}
                    disabled={locked}
                    title="{c.hex} · {c.weight}% — set {keyLabel(key)}"
                    aria-label="Use {c.hex} for {keyLabel(key)}"
                    data-dominant
                ></button>
            {:else}
                <span class="bg-bg-primary h-full w-full animate-pulse"></span>
            {/each}
        </div>

        <div class="flex gap-1">
            <select
                class="border-border bg-bg-primary text-fg-primary h-7 min-w-0 flex-1 border px-1.5 text-[11.5px] outline-none focus:border-[var(--color-accent)]"
                bind:value={extractMode}
                aria-label="Extraction style"
            >
                {#each MODE_GROUPS as g (g.label)}
                    <optgroup label={g.label}>
                        {#each g.modes as m (m)}
                            <option value={m}>{title(m)}</option>
                        {/each}
                    </optgroup>
                {/each}
            </select>
            <button
                type="button"
                class="border-border text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-7 shrink-0 items-center gap-1.5 border px-2.5 text-[11.5px] transition-colors disabled:opacity-40"
                onclick={extract}
                disabled={extracting}
                aria-busy={extracting || undefined}
                title="Build a full palette from this wallpaper and add it as a variant"
                data-extract
            >
                <Icon name="extract" size="h-3 w-3" />{extracting ? 'Extracting…' : 'Extract'}
            </button>
        </div>
    </section>
{/if}
