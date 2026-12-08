<script lang="ts">
    import Icon from '$lib/components/shared/Icon.svelte';
    import ThemePicker from './ThemePicker.svelte';
    import Segmented from '$lib/components/shared/Segmented.svelte';
    import Switch from '$lib/components/shared/Switch.svelte';
    import {
        getBusy,
        getDirty,
        getIsWritable,
        getMode,
        redo,
        revert,
        saveTheme,
        setMode,
        undo,
        type Mode,
    } from '$lib/stores/editor.svelte';
    import {getCanRedo, getCanUndo} from '$lib/stores/history.svelte';
    import {getLiveEnabled, getLivePending, getLivePreviewUsed, setLiveEnabled} from '$lib/stores/ui.svelte';

    const MODES = [
        {value: 'dark' as const, label: 'Dark', icon: 'moon' as const},
        {value: 'light' as const, label: 'Light', icon: 'sun' as const},
    ];

    let writable = $derived(getIsWritable());
    let busy = $derived(getBusy());
    let showRevert = $derived(getDirty() || getLivePreviewUsed());
</script>

{#snippet icon(path: string)}
    <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true"><path d={path} /></svg>
{/snippet}

<header class="bg-bg-secondary border-border flex h-10 shrink-0 items-center gap-2 border-b px-2">
    <ThemePicker />
    <Segmented options={MODES} value={getMode()} onchange={(m: Mode) => setMode(m)} size="sm" label="Mode" />

    <span class="flex-1"></span>

    <div class="flex items-center">
        <button
            type="button"
            class="text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-7 w-7 items-center justify-center disabled:opacity-30 disabled:hover:bg-transparent"
            onclick={undo}
            disabled={!getCanUndo()}
            aria-label="Undo"
            title="Undo (Ctrl+Z)">{@render icon('M9 14L4 9l5-5M4 9h11a5 5 0 010 10h-3')}</button
        >
        <button
            type="button"
            class="text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-7 w-7 items-center justify-center disabled:opacity-30 disabled:hover:bg-transparent"
            onclick={redo}
            disabled={!getCanRedo()}
            aria-label="Redo"
            title="Redo (Ctrl+Shift+Z)">{@render icon('M15 14l5-5-5-5M20 9H9a5 5 0 000 10h3')}</button
        >
    </div>

    <Switch checked={getLiveEnabled()} onchange={setLiveEnabled} size="sm" label="Live preview" title="Live desktop preview" class="px-1.5">
        <span class="flex items-center gap-1 text-[11.5px] {getLiveEnabled() ? 'text-fg-primary' : 'text-fg-dimmed'}"><Icon name="live" size="h-3 w-3" />Live</span>
        {#if getLivePending()}<span class="bg-accent h-1 w-1 animate-pulse"></span>{/if}
    </Switch>

    {#if showRevert}
        <button
            type="button"
            class="text-fg-secondary hover:text-fg-primary hover:bg-bg-hover flex h-7 items-center gap-1.5 px-2.5 text-[12px] disabled:opacity-40"
            onclick={revert}
            disabled={busy}
            title="Reload from disk and revert preview"><Icon name="revert" />Revert</button
        >
    {/if}
    <button
        type="button"
        class="border-border text-fg-primary hover:bg-bg-hover flex h-7 items-center gap-1.5 border px-3 text-[12px] disabled:opacity-40 disabled:hover:bg-transparent"
        onclick={() => saveTheme(false)}
        disabled={!writable || busy}
        title={writable ? 'Save (Ctrl+S)' : 'Read-only theme'}><Icon name="save" />Save</button
    >
    <button
        type="button"
        class="bg-accent text-accent-fg hover:bg-accent-hover flex h-7 items-center gap-1.5 px-3 text-[12px] font-semibold disabled:opacity-40"
        onclick={() => saveTheme(true)}
        disabled={busy}
        title={writable ? 'Save & apply (Ctrl+Enter)' : 'Apply preview (Ctrl+Enter)'}><Icon name="apply" />{writable ? 'Save & Apply' : 'Apply'}</button
    >
</header>
