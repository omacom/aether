<script lang="ts">
    import TopBar from '$lib/components/layout/TopBar.svelte';
    import ExportThemeDialog from '$lib/components/layout/ExportThemeDialog.svelte';
    import SaveDialog from '$lib/components/blueprints/SaveDialog.svelte';
    import ConfirmDialog from '$lib/components/shared/ConfirmDialog.svelte';
    import Kbd from '$lib/components/shared/Kbd.svelte';
    import Switch from '$lib/components/shared/Switch.svelte';
    import SearchIcon from '$lib/components/shared/SearchIcon.svelte';
    import {
        getIsApplying,
        getIsExtracting,
        getIsAdjusting,
        isWallpaperSource,
        getWallpaperPath,
        getAdjustments,
        getExtractionMode,
        getPaletteCurvePoints,
        isDirty,
        reset as resetTheme,
    } from '$lib/stores/theme.svelte';
    import {getCanUndo, getCanRedo} from '$lib/stores/history.svelte';
    import {clearActive} from '$lib/stores/activeTheme.svelte';
    import {getSavedThemeFolders} from '$lib/stores/themeFolders.svelte';
    import {
        showToast,
        getLiveApply,
        setLiveApply,
        getLivePending,
        openCommandPalette,
        getSaveBlueprintOpen,
        setSaveBlueprintOpen,
    } from '$lib/stores/ui.svelte';
    import {
        applyTheme,
        requestThemeApply,
        saveThemeAsNew,
        undoAction,
        redoAction,
    } from '$lib/actions/themeActions';
    import {DEFAULT_ADJUSTMENTS} from '$lib/types/theme';
    import {EXTRACTION_MODES} from '$lib/constants/colors';
    import {t, N_, getFormatLocale} from '$lib/i18n/i18n.svelte';

    let showApplyMenu = $state(false);
    let showMoreMenu = $state(false);
    let showExportDialog = $state(false);
    let confirmKind = $state<'revert' | 'reset' | null>(null);

    const CONFIRM_CONFIG = {
        revert: {
            title: N_('Revert system theme?'),
            body: N_(
                'This will roll your desktop back to its default theme. Your editor state stays intact, so you can re-apply afterwards.'
            ),
            confirmLabel: N_('Revert'),
            run: () => handleClear(),
        },
        reset: {
            title: N_('Reset editor?'),
            body: N_(
                'Clears the current palette, wallpaper, adjustments, and overrides from the editor. This does not change anything on disk.'
            ),
            confirmLabel: N_('Reset'),
            run: () => handleReset(),
        },
    } as const;

    // The name of the folder that the last save used for this wallpaper.
    let title = $derived(
        getSavedThemeFolders()[getWallpaperPath()] || t('Untitled theme')
    );
    let wallpaperPath = $derived(getWallpaperPath());
    let fileName = $derived(wallpaperPath.split(/[\\/]/).pop() ?? '');
    let modeLabel = $derived(
        t(
            EXTRACTION_MODES.find(m => m.value === getExtractionMode())
                ?.label ?? getExtractionMode()
        ).toLocaleLowerCase(getFormatLocale())
    );
    let adjusted = $derived.by(() => {
        const current = getAdjustments() as unknown as Record<string, number>;
        const changed = Object.entries(DEFAULT_ADJUSTMENTS).some(
            ([key, value]) => current[key] !== value
        );
        return changed || getPaletteCurvePoints().length > 0;
    });
    // The file name, the palette mode and the adjusted mark are separate
    // items.
    let subtitleText = $derived(
        wallpaperPath
            ? [
                  fileName,
                  ...(isWallpaperSource() ? [modeLabel] : []),
                  ...(adjusted ? [t('adjusted')] : []),
              ].join(' · ')
            : t('No wallpaper')
    );

    let undoEnabled = $derived(getCanUndo());
    let redoEnabled = $derived(getCanRedo());
    let liveApply = $derived(getLiveApply());
    let livePending = $derived(getLivePending());
    let applying = $derived(getIsApplying());
    let busy = $derived(applying || getIsAdjusting() || getIsExtracting());
    let dirty = $derived(isDirty());
    let menuOpen = $derived(showApplyMenu || showMoreMenu);

    function closeMenus() {
        showApplyMenu = false;
        showMoreMenu = false;
    }

    async function handleClear() {
        try {
            const {ClearTheme} = await import(
                '../../../../wailsjs/go/main/App'
            );
            await ClearTheme();
            clearActive();
            showToast(t('Reverted to system theme'));
        } catch {
            showToast(t('Couldn’t revert — see logs for details'));
        }
    }

    async function handleReset() {
        try {
            const {ResetState} = await import(
                '../../../../wailsjs/go/main/App'
            );
            await ResetState();
            resetTheme();
            showToast(t('Editor reset'));
        } catch {
            resetTheme();
            showToast(t('Editor reset'));
        }
    }
</script>

<svelte:window
    onkeydown={e => {
        if (e.key === 'Escape' && menuOpen) closeMenus();
    }}
/>

{#snippet divider()}
    <span class="bg-border mx-1 h-[18px] w-px shrink-0" aria-hidden="true"
    ></span>
{/snippet}

{#snippet iconButton(
    label: string,
    hint: string,
    run: () => void,
    enabled: boolean,
    path: string
)}
    <button
        type="button"
        class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[34px] w-[34px] items-center justify-center transition-colors disabled:cursor-default disabled:bg-transparent disabled:opacity-45"
        onclick={run}
        disabled={!enabled}
        aria-label={label}
        title={hint}
    >
        <svg
            class="h-[15px] w-[15px]"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"><path d={path}></path></svg
        >
    </button>
{/snippet}

{#snippet menuPanel(widthClass: string, items: import('svelte').Snippet)}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <div
        class="fixed inset-0 z-30"
        onclick={closeMenus}
        role="presentation"
    ></div>
    <div
        class="bg-bg-secondary border-border shadow-(--shadow-panel) absolute end-0 top-[calc(100%+8px)] z-40 border py-1 {widthClass}"
        role="menu"
    >
        {@render items()}
    </div>
{/snippet}

{#snippet menuItem(label: string, hint: string, run: () => void)}
    <button
        type="button"
        class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[30px] w-full items-center justify-between gap-4 px-3 text-start text-[12px] transition-colors"
        role="menuitem"
        onclick={() => {
            closeMenus();
            run();
        }}
    >
        <span>{label}</span>
        <span
            class="text-fg-secondary font-mono text-[10.5px] font-medium"
            dir="ltr">{hint}</span
        >
    </button>
{/snippet}

<TopBar {title}>
    {#snippet badge()}
        {#if dirty}
            <span
                class="text-fg-secondary flex shrink-0 items-center gap-1.5 text-[11.5px]"
                title={t('The desktop does not have these changes yet.')}
            >
                <span class="bg-warning h-1.5 w-1.5" aria-hidden="true"></span>
                {t('Not applied')}
            </span>
        {/if}
    {/snippet}
    {#snippet subtitle()}
        {subtitleText}
    {/snippet}
    {#snippet actions()}
        {@render iconButton(
            t('Undo'),
            t('Undo ({shortcut})', {shortcut: 'Ctrl+Z'}),
            undoAction,
            undoEnabled,
            'M9 14 4 9l5-5 M4 9h10.5a5.5 5.5 0 0 1 0 11H11'
        )}
        {@render iconButton(
            t('Redo'),
            t('Redo ({shortcut})', {shortcut: 'Ctrl+Shift+Z'}),
            redoAction,
            redoEnabled,
            'm15 14 5-5-5-5 M20 9H9.5a5.5 5.5 0 0 0 0 11H13'
        )}
        <button
            type="button"
            class="bg-bg-surface border-border text-fg-secondary hover:border-border-focus flex h-[34px] min-w-0 items-center gap-2 border px-2.5 text-[12px] transition-colors min-[975px]:pe-1.5 xl:w-[232px]"
            onclick={openCommandPalette}
            aria-label={t('Search commands')}
            title={t('Search commands ({shortcut})', {shortcut: 'Ctrl+P'})}
        >
            <SearchIcon size="h-[13px] w-[13px]" />
            <span class="hidden flex-1 truncate text-start xl:inline"
                >{t('Search commands…')}</span
            >
            <span class="hidden min-[975px]:inline"><Kbd>Ctrl P</Kbd></span>
        </button>
        {@render divider()}
        <Switch
            checked={liveApply}
            onchange={setLiveApply}
            size="sm"
            class="hover:bg-bg-hover h-[34px] pe-2.5 ps-2 text-[12px] transition-colors {liveApply
                ? 'text-fg-primary'
                : 'text-fg-secondary'}"
            title={!liveApply
                ? t('Auto-apply theme on every edit (debounced)')
                : livePending
                  ? t('Live preview: the latest changes are syncing')
                  : t(
                        'Live preview on. Every edit applies automatically. Press {shortcut} to revert.',
                        {shortcut: 'Ctrl+Z'}
                    )}
        >
            <span class="flex items-center gap-1.5">
                {liveApply && livePending ? t('Syncing') : t('Live apply')}
                {#if liveApply && livePending}
                    <span
                        class="bg-accent h-1.5 w-1.5 animate-pulse"
                        aria-hidden="true"
                    ></span>
                {/if}
            </span>
        </Switch>
        <button
            type="button"
            class="border-border text-fg-primary hover:bg-bg-hover hover:border-border-focus h-[34px] border px-3 text-[12px] font-medium transition-colors disabled:opacity-50"
            title={t('Save a copy in the Library ({shortcut})', {
                shortcut: 'Ctrl+S',
            })}
            disabled={busy}
            onclick={() => {
                closeMenus();
                setSaveBlueprintOpen(true);
            }}>{t('Save blueprint')}</button
        >
        <div class="relative">
            <button
                type="button"
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[34px] w-[34px] items-center justify-center transition-colors"
                onclick={() => {
                    const open = !showMoreMenu;
                    closeMenus();
                    showMoreMenu = open;
                }}
                aria-label={t('More actions')}
                aria-haspopup="menu"
                aria-expanded={showMoreMenu}
                title={t('More actions')}
            >
                <svg
                    class="h-4 w-4"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="3"
                    stroke-linecap="round"
                    aria-hidden="true"
                    ><path d="M5 12h.01M12 12h.01M19 12h.01"></path></svg
                >
            </button>
            {#if showMoreMenu}
                {#snippet moreItems()}
                    <button
                        type="button"
                        class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[30px] w-full items-center px-3 text-start text-[12px] transition-colors"
                        role="menuitem"
                        onclick={() => {
                            closeMenus();
                            showExportDialog = true;
                        }}>{t('Export theme…')}</button
                    >
                    <div class="bg-border my-1 h-px" role="separator"></div>
                    {#each [{kind: 'revert', label: t('Revert system theme…'), hint: t('Roll the desktop back to its default theme')}, {kind: 'reset', label: t('Reset editor…'), hint: t('Clear palette, wallpaper and overrides')}] as const as item}
                        <button
                            type="button"
                            class="hover:bg-bg-hover flex w-full flex-col gap-px px-3 py-2 text-start transition-colors"
                            role="menuitem"
                            onclick={() => {
                                closeMenus();
                                confirmKind = item.kind;
                            }}
                        >
                            <span class="text-destructive text-[12px]"
                                >{item.label}</span
                            >
                            <span class="text-fg-secondary text-[11px]"
                                >{item.hint}</span
                            >
                        </button>
                    {/each}
                {/snippet}
                {@render menuPanel('w-[260px]', moreItems)}
            {/if}
        </div>
        <div class="relative ms-1 flex">
            <button
                type="button"
                class="bg-accent text-accent-fg hover:bg-accent-hover flex h-[34px] items-center gap-2.5 px-3.5 text-[12px] font-semibold transition-colors disabled:opacity-50"
                onclick={requestThemeApply}
                disabled={busy}
                title={getSavedThemeFolders()[wallpaperPath]
                    ? t('Update {name} and apply it to your desktop', {
                          name: title,
                      })
                    : t('Save a theme folder and apply it to your desktop')}
            >
                <span>{applying ? t('Applying…') : t('Apply theme')}</span>
            </button>
            <button
                type="button"
                class="bg-accent text-accent-fg hover:bg-accent-hover flex h-[34px] w-7 items-center justify-center shadow-[inset_1px_0_0_rgba(0,0,0,0.18)] transition-colors disabled:opacity-50 rtl:shadow-[inset_-1px_0_0_rgba(0,0,0,0.18)]"
                onclick={() => {
                    const open = !showApplyMenu;
                    closeMenus();
                    showApplyMenu = open;
                }}
                disabled={busy}
                aria-label={t('More apply options')}
                aria-haspopup="menu"
                aria-expanded={showApplyMenu}
                title={t('More apply options')}
            >
                <svg
                    class="h-3 w-3"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2.2"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"><path d="m6 9 6 6 6-6"></path></svg
                >
            </button>
            {#if showApplyMenu}
                {#snippet applyItems()}
                    {@render menuItem(
                        t('Save as new folder…'),
                        'Ctrl J',
                        saveThemeAsNew
                    )}
                    {@render menuItem(t('Apply only'), 'Ctrl ↵', applyTheme)}
                {/snippet}
                {@render menuPanel('min-w-[220px]', applyItems)}
            {/if}
        </div>
    {/snippet}
</TopBar>

<ExportThemeDialog
    open={showExportDialog}
    onclose={() => (showExportDialog = false)}
/>

<SaveDialog
    open={getSaveBlueprintOpen()}
    onclose={() => setSaveBlueprintOpen(false)}
    onsave={() => setSaveBlueprintOpen(false)}
/>

{#if confirmKind}
    {@const cfg = CONFIRM_CONFIG[confirmKind]}
    <ConfirmDialog
        open={true}
        title={t(cfg.title)}
        body={t(cfg.body)}
        confirmLabel={t(cfg.confirmLabel)}
        danger={true}
        onconfirm={() => {
            const run = cfg.run;
            confirmKind = null;
            run();
        }}
        oncancel={() => (confirmKind = null)}
    />
{/if}
