<script lang="ts">
    import type {Snippet} from 'svelte';
    import TerminalArt from './TerminalArt.svelte';
    import {completePalette, isValidHex} from '$lib/utils/color';
    import {t, formatNumber} from '$lib/i18n/i18n.svelte';

    // One card of the Library: the art with a terminal sample, the 16-color
    // strip, the name, the meta line and the actions. Blueprint cards and
    // system theme cards use it.
    let {
        name,
        colors,
        thumbnail = '',
        slug,
        meta,
        tags,
        active = false,
        editTitle = '',
        onedit,
        applyLabel,
        applyDisabled = false,
        applyTitle = '',
        damaged,
        editDisabledTitle = '',
        onapply,
        ondelete,
    }: {
        name: string;
        colors: string[];
        thumbnail?: string;
        slug: string;
        meta: string;
        tags?: Snippet;
        active?: boolean;
        editTitle?: string;
        onedit: () => void;
        applyLabel?: string;
        applyDisabled?: boolean;
        applyTitle?: string;
        // A theme.toml that Omarchy cannot read, with the line at fault.
        damaged?: {line?: number};
        // Why `Edit` is off, when it is not for want of colors.
        editDisabledTitle?: string;
        onapply: () => void;
        ondelete?: () => void;
    } = $props();

    let confirmingDelete = $state(false);
    let cancelButton = $state<HTMLButtonElement | null>(null);
    let deleteButton = $state<HTMLButtonElement | null>(null);
    let hasColors = $derived(colors.some(isValidHex));
    let palette = $derived(completePalette(colors));

    $effect(() => {
        if (confirmingDelete) cancelButton?.focus();
    });

    function cancelDelete() {
        confirmingDelete = false;
        queueMicrotask(() => deleteButton?.focus());
    }
</script>

<article
    class="bg-bg-secondary @container flex flex-col border transition-colors {active
        ? 'border-accent'
        : 'border-border hover:border-border-focus'}"
    data-theme-card={name}
    data-active={active}
    tabindex="-1"
>
    <div
        class="relative h-[168px] shrink-0 overflow-hidden"
        style:background-color={hasColors
            ? palette[0]
            : 'var(--color-bg-surface)'}
    >
        {#if thumbnail}
            <img
                src={thumbnail}
                alt=""
                class="absolute inset-0 h-full w-full object-cover"
            />
        {/if}
        {#if damaged}
            <div
                class="flex h-full flex-col items-center justify-center gap-1.5 px-4 text-center"
            >
                <span class="bg-warning h-1.5 w-1.5" aria-hidden="true"></span>
                <span class="text-fg-primary text-[12px] font-semibold"
                    >{t('theme.toml is damaged')}</span
                >
                {#if damaged.line}
                    <span class="text-fg-secondary text-[12px]"
                        >{t('Line {n}', {n: formatNumber(damaged.line)})}</span
                    >
                {/if}
            </div>
        {:else if hasColors}
            <TerminalArt
                colors={palette}
                {slug}
                topOffset={thumbnail ? 72 : 40}
            />
        {:else if !thumbnail}
            <div
                class="text-fg-secondary flex h-full items-center justify-center text-[12px]"
            >
                {t('No palette available')}
            </div>
        {/if}
        {#if active}
            <span
                class="bg-overlay text-overlay-fg absolute start-2.5 top-2.5 inline-flex items-center gap-1.5 px-2 py-[3px] text-[11px] font-semibold"
                data-active-badge
            >
                <span class="bg-success h-1.5 w-1.5" aria-hidden="true"></span>
                {t('Active')}
            </span>
        {/if}
    </div>

    <div class="flex h-2" dir="ltr" aria-hidden="true" data-color-strip>
        {#each hasColors ? palette : [] as color, i (i)}
            <span class="flex-1" style:background-color={color}></span>
        {/each}
    </div>

    {#if confirmingDelete}
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="flex items-center gap-2 py-3 pe-3 ps-3.5"
            onkeydown={e => {
                if (e.key === 'Escape') {
                    e.stopPropagation();
                    cancelDelete();
                }
            }}
        >
            <span class="text-fg-primary min-w-0 flex-1 truncate text-[12.5px]"
                >{t('Delete "{name}"?', {name})}</span
            >
            <button
                type="button"
                bind:this={cancelButton}
                class="border-border text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-[30px] border px-2.5 text-[12px] transition-colors"
                onclick={cancelDelete}>{t('Cancel')}</button
            >
            <button
                type="button"
                class="border-destructive text-destructive hover:bg-destructive hover:text-destructive-fg h-[30px] border px-3 text-[12px] font-semibold transition-colors"
                onclick={() => {
                    confirmingDelete = false;
                    ondelete?.();
                }}>{t('Delete')}</button
            >
        </div>
    {:else}
        <div
            class="@[280px]:flex-row @[280px]:items-center flex flex-col gap-2.5 py-3 pe-3 ps-3.5"
        >
            <div class="min-w-0 flex-1">
                <h2
                    class="text-fg-primary truncate text-[13.5px] font-semibold"
                    title={name}
                >
                    {name}
                </h2>
                <div
                    class="text-fg-secondary flex flex-wrap items-center gap-x-1.5 gap-y-1 text-[11.5px]"
                >
                    <span>{meta}</span>
                    {#if tags}
                        {@render tags()}
                    {/if}
                </div>
            </div>
            <div class="flex shrink-0 items-center gap-2">
                {#if ondelete}
                    <button
                        type="button"
                        bind:this={deleteButton}
                        class="text-fg-secondary hover:text-destructive hover:bg-bg-hover flex h-[30px] w-[30px] items-center justify-center transition-colors"
                        onclick={() => (confirmingDelete = true)}
                        aria-label={t('Delete {name}', {name})}
                        title={t('Delete')}
                    >
                        <svg
                            class="h-3.5 w-3.5"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            stroke-width="2"
                            stroke-linecap="round"
                            stroke-linejoin="round"
                            aria-hidden="true"
                        >
                            <path d="M3 6h18 M8 6V4h8v2 M19 6l-1 14H6L5 6"
                            ></path>
                        </svg>
                    </button>
                {/if}
                <button
                    type="button"
                    class="border-border text-fg-primary hover:bg-bg-hover hover:border-border-focus h-[30px] border px-2.5 text-[12px] transition-colors disabled:opacity-50"
                    onclick={onedit}
                    disabled={!!editDisabledTitle || !hasColors}
                    title={editDisabledTitle ||
                        (hasColors
                            ? editTitle
                            : t('No editable colors in this theme'))}
                    >{t('Edit')}</button
                >
                <button
                    type="button"
                    class="bg-accent text-accent-fg hover:bg-accent-hover disabled:bg-bg-elevated disabled:text-fg-secondary h-[30px] px-3 text-[12px] font-semibold transition-colors disabled:cursor-default"
                    onclick={onapply}
                    disabled={applyDisabled}
                    title={applyTitle}>{applyLabel ?? t('Apply')}</button
                >
            </div>
        </div>
    {/if}
</article>
