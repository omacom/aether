<script lang="ts">
    import {
        getExportState,
        getExportResult,
        dismissExportResult,
        openExportFolder,
        cancelExport,
    } from '$lib/stores/favoritesExport.svelte';
    import {getScreen} from '$lib/stores/ui.svelte';
    import {formatNumber, t, tn} from '$lib/i18n/i18n.svelte';

    let state = $derived(getExportState());
    let result = $derived(getExportResult());
    let percent = $derived(
        state.total > 0
            ? Math.min(100, Math.round((state.index / state.total) * 100))
            : 0
    );
    let label = $derived(
        state.phase === 'archive' ? t('Archiving') : t('Downloading')
    );
</script>

{#if state.active}
    <!--
      Sits directly above the Editor status bar (30 px). Other screens have no
      status bar, so it sits at the bottom edge there. App chrome, not an image
      overlay, so it uses theme tokens and stays legible in light mode.
    -->
    <div
        class="bg-bg-secondary border-border fixed {getScreen() === 'editor'
            ? 'bottom-[30px]'
            : 'bottom-0'} end-0 start-[var(--rail-width,68px)] z-[90] border-t"
    >
        <div class="flex h-10 items-center gap-3 px-4">
            <span class="text-fg-secondary shrink-0 text-[12px]">
                {label}
                {#if state.total > 0}<span class="font-mono tabular-nums"
                        >{formatNumber(state.index)}/{formatNumber(
                            state.total
                        )}</span
                    >{/if}
            </span>
            {#if state.name}
                <span
                    class="text-fg-dimmed min-w-0 flex-1 truncate font-mono text-[11px]"
                    >{state.name}</span
                >
            {:else}
                <span class="min-w-0 flex-1"></span>
            {/if}
            <button
                type="button"
                class="text-destructive hover:bg-bg-hover h-7 shrink-0 px-2.5 text-[12px] transition-colors duration-100"
                onclick={cancelExport}>{t('Cancel')}</button
            >
        </div>
        <div
            class="bg-bg-elevated h-0.5 w-full"
            role="progressbar"
            aria-label={t('Favorites export progress')}
            aria-valuenow={percent}
            aria-valuemin={0}
            aria-valuemax={100}
        >
            <div
                class="bg-accent h-full transition-[width] duration-150"
                style:width="{percent}%"
            ></div>
        </div>
    </div>
{:else if result}
    <div
        class="bg-bg-secondary border-border fixed {getScreen() === 'editor'
            ? 'bottom-[30px]'
            : 'bottom-0'} end-0 start-[var(--rail-width,68px)] z-[90] border-t px-4 py-2 text-[12px]"
    >
        <div class="flex min-h-7 items-center gap-2">
            <p class="text-fg-primary min-w-0 flex-1" role="status">
                {tn(
                    'Exported {exported} of {count} favorite',
                    'Exported {exported} of {count} favorites',
                    result.total,
                    {exported: result.exported}
                )}
            </p>
            <button
                type="button"
                class="text-accent hover:text-accent-hover hover:bg-bg-hover h-7 shrink-0 px-2.5 transition-colors"
                onclick={openExportFolder}>{t('Open folder')}</button
            >
            <button
                type="button"
                class="text-fg-secondary hover:text-fg-primary hover:bg-bg-hover h-7 shrink-0 px-2.5 transition-colors"
                onclick={dismissExportResult}>{t('Dismiss')}</button
            >
        </div>
        {#if result.skipped?.length}
            <details class="text-fg-secondary mt-1 text-[11.5px]">
                <summary class="cursor-pointer py-1"
                    >{tn(
                        '{count} skipped file',
                        '{count} skipped files',
                        result.skipped.length
                    )}</summary
                >
                <ul class="mt-1 max-h-32 space-y-1 overflow-y-auto">
                    {#each result.skipped as item}
                        <li class="break-words">
                            <span class="font-mono" dir="ltr">{item.path}</span
                            >: {item.reason}
                        </li>
                    {/each}
                </ul>
            </details>
        {/if}
    </div>
{/if}
