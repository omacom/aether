<script lang="ts">
    import ContextMenu from '$lib/components/shared/ContextMenu.svelte';
    import {
        BUILT_IN_LOOKS,
        deleteCustomLook,
        exportCustomLooksJson,
        getCustomLooks,
        importCustomLooksJson,
        lookMatches,
        saveCustomLook,
        type Look,
    } from '$lib/stores/looks.svelte';
    import {
        DEFAULT_FILTERS,
        renderToCanvas,
        type Filters,
    } from '$lib/utils/canvas-filters';
    import {showToast} from '$lib/stores/ui.svelte';

    let {
        filters,
        source,
        onapply,
    }: {
        filters: Filters;
        // One small copy of the image. Each look thumbnail renders from it.
        source: HTMLImageElement | null;
        onapply: (look: Look) => void;
    } = $props();

    let customLooks = $derived(getCustomLooks());
    let count = $derived(BUILT_IN_LOOKS.length + customLooks.length);

    // A thumbnail renders 1 time for each look and each source. A filter
    // change on the page does not render the thumbnails again.
    const canvases = new Map<string, HTMLCanvasElement>();
    const rendered = new Map<string, string>();
    let renderedSource: HTMLImageElement | null = null;

    const thumbKey = (look: Look, custom: boolean) =>
        (custom ? 'custom:' : 'built-in:') + look.name;

    function thumb(node: HTMLCanvasElement, key: string) {
        canvases.set(key, node);
        rendered.delete(key);
        draw();
        return {
            destroy() {
                if (canvases.get(key) === node) canvases.delete(key);
                rendered.delete(key);
            },
        };
    }

    function allLooks(): {look: Look; key: string}[] {
        return [
            ...BUILT_IN_LOOKS.map(l => ({look: l, key: thumbKey(l, false)})),
            ...customLooks.map(l => ({look: l, key: thumbKey(l, true)})),
        ];
    }

    function draw() {
        if (!source) return;
        if (renderedSource !== source) {
            renderedSource = source;
            rendered.clear();
        }
        for (const {look, key} of allLooks()) {
            const canvas = canvases.get(key);
            if (!canvas) continue;
            const signature = JSON.stringify(look.values);
            if (rendered.get(key) === signature) continue;
            rendered.set(key, signature);
            renderToCanvas(
                source,
                {...DEFAULT_FILTERS, ...look.values},
                canvas
            );
        }
    }

    $effect(() => {
        const _ = source;
        const __ = customLooks;
        draw();
    });

    let menu = $state<{x: number; y: number} | null>(null);

    function openMenu(e: MouseEvent) {
        const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
        menu = {x: rect.left, y: rect.bottom + 4};
    }

    function saveLook() {
        const name = prompt('Look name:', 'My look')?.trim();
        if (!name) return;
        if (!saveCustomLook(name, filters)) {
            showToast('No adjustments to save');
            return;
        }
        showToast(`Saved "${name}"`);
    }

    function exportLooks() {
        const blob = new Blob([exportCustomLooksJson()], {
            type: 'application/json',
        });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = 'aether-presets.json';
        a.click();
        URL.revokeObjectURL(url);
    }

    function importLooks() {
        const input = document.createElement('input');
        input.type = 'file';
        input.accept = 'application/json,.json';
        input.onchange = async () => {
            const file = input.files?.[0];
            if (!file) return;
            try {
                const count = importCustomLooksJson(await file.text());
                showToast(
                    count === 1 ? 'Imported 1 look' : `Imported ${count} looks`
                );
            } catch (e: any) {
                showToast('Import failed: ' + (e?.message || 'bad JSON'));
            }
        };
        input.click();
    }

    let menuItems = $derived([
        {kind: 'item' as const, label: 'Save current look', onSelect: saveLook},
        {kind: 'item' as const, label: 'Import looks', onSelect: importLooks},
        {
            kind: 'item' as const,
            label: 'Export looks',
            onSelect: exportLooks,
        },
    ]);
</script>

{#snippet look(item: Look, custom: boolean)}
    {@const selected = lookMatches(filters, item)}
    <div class="group relative min-w-0 max-[1099px]:w-24 max-[1099px]:shrink-0">
        <button
            type="button"
            class="block w-full border text-left transition-colors {selected
                ? 'border-accent'
                : 'border-border hover:border-border-focus'}"
            aria-pressed={selected}
            title={item.name}
            onclick={() => onapply(item)}
        >
            <canvas
                use:thumb={thumbKey(item, custom)}
                class="bg-bg-surface block h-[58px] w-full object-cover max-[1099px]:h-[44px]"
                aria-hidden="true"
            ></canvas>
            <span
                class="block truncate px-1.5 py-1 text-[11.5px] {selected
                    ? 'text-fg-primary bg-accent-muted'
                    : 'text-fg-secondary'}">{item.name}</span
            >
        </button>
        {#if custom}
            <button
                type="button"
                class="bg-overlay text-overlay-fg hover:text-destructive absolute right-0 top-0 flex h-6 w-6 items-center justify-center text-[11px] opacity-0 transition-opacity focus:opacity-100 group-hover:opacity-100"
                onclick={() => deleteCustomLook(item.name)}
                title="Delete look"
                aria-label="Delete {item.name}">✕</button
            >
        {/if}
    </div>
{/snippet}

<section
    class="border-border bg-bg-secondary flex min-h-0 flex-col border-r max-[1099px]:h-[96px] max-[1099px]:flex-row max-[1099px]:border-b max-[1099px]:border-r-0"
    aria-label="Looks"
>
    <div
        class="flex shrink-0 items-center justify-between gap-2 px-3.5 py-3 max-[1099px]:flex-col max-[1099px]:justify-center max-[1099px]:py-1"
    >
        <h2
            class="text-fg-secondary text-[10px] font-semibold uppercase tracking-[0.14em]"
        >
            Looks
            <span class="text-fg-secondary ml-1 font-mono">{count}</span>
        </h2>
        <button
            type="button"
            class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-6 w-6 items-center justify-center text-[14px] transition-colors"
            onclick={openMenu}
            aria-label="Looks menu"
            aria-haspopup="menu"
            title="Save, import and export looks">⋯</button
        >
    </div>
    <div
        class="grid min-h-0 flex-1 grid-cols-2 content-start gap-2 overflow-y-auto px-3.5 pb-3.5 max-[1099px]:flex max-[1099px]:items-center max-[1099px]:overflow-x-auto max-[1099px]:overflow-y-hidden max-[1099px]:px-2 max-[1099px]:pb-0"
    >
        {#each BUILT_IN_LOOKS as item (item.name)}
            {@render look(item, false)}
        {/each}
        {#each customLooks as item (item.name)}
            {@render look(item, true)}
        {/each}
    </div>
</section>

<ContextMenu
    open={menu !== null}
    x={menu?.x ?? 0}
    y={menu?.y ?? 0}
    items={menuItems}
    onclose={() => (menu = null)}
/>
