<script lang="ts">
    import {untrack} from 'svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {
        captureApplyRequest,
        exportTheme,
        noteCheckFailed,
        undoAction,
        unusableMessage,
    } from '$lib/actions/themeActions';
    import {showSettingsCleared} from '$lib/actions/writeGate';
    import {getWriteError} from '$lib/stores/writeGate.svelte';
    import {clearAllSettings} from '$lib/stores/themeDocument.svelte';
    import Modal from '$lib/components/shared/Modal.svelte';
    import DialogHeader from '$lib/components/shared/DialogHeader.svelte';
    import DialogFooter from '$lib/components/shared/DialogFooter.svelte';
    import PlanNotices from '$lib/components/shared/PlanNotices.svelte';
    import WarningNote from '$lib/components/shared/WarningNote.svelte';
    import {PlanView} from './outputPlan.svelte';
    import {
        getOmarchyCapabilities,
        initOmarchyCapabilities,
    } from '$lib/stores/omarchy.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    // The Export theme dialog. The Editor top bar opens it from the
    // More actions menu.
    let {open, onclose}: {open: boolean; onclose: () => void} = $props();

    let exportName = $state('');
    let installToOmarchy = $state(false);
    let exportNameInput = $state<HTMLInputElement | null>(null);
    let busy = $state(false);
    const view = new PlanView(true);

    initOmarchyCapabilities();

    $effect(() => {
        if (!open) {
            untrack(() => view.reset());
            return;
        }
        exportNameInput?.focus();
        untrack(() => void view.load(exportName.trim(), captureApplyRequest()));
    });

    let request = $derived(open ? captureApplyRequest() : null);
    // A theme whose write raises nothing needs no plan to name its format.
    let format = $derived(
        view.plan?.format ??
            (getOmarchyCapabilities().themeToml ? 'theme.toml' : 'colors.toml')
    );
    // On an Omarchy without theme.toml, the export has the shown mode only.
    let oneModeWallpapers = $derived.by(() => {
        const other = request?.otherMode;
        if (!request || !other || getOmarchyCapabilities().themeToml)
            return false;
        const shown = [request.wallpaperPath, ...request.additionalImages];
        return [other.wallpaperPath, ...other.additionalImages].some(
            path => path && !shown.includes(path)
        );
    });

    function clearSettings() {
        if (!clearAllSettings()) return;
        showSettingsCleared(undoAction);
        void view.load(exportName.trim(), captureApplyRequest());
    }

    function close() {
        if (!busy) onclose();
    }

    async function handleExport() {
        const name = exportName.trim();
        if (!name || busy || view.checking) return;
        busy = true;
        try {
            const loaded = await view.load(name, captureApplyRequest());
            // A new notice is shown first. The next press confirms it.
            if (!open || !loaded.ok || !loaded.seen) return;
            const written = await exportTheme(
                name,
                installToOmarchy,
                loaded.plan
            );
            if (written === null) {
                // `Nothing was saved` replaces this dialog.
                if (getWriteError()) onclose();
                return;
            }
            const {path, unusable} = written;
            // Path ends with .../omarchy-{slug}-theme — pull the slug so the
            // user can see what name actually went into Omarchy's menu.
            const slug = path.match(/omarchy-(.+)-theme$/)?.[1] ?? name;
            showToast(
                installToOmarchy
                    ? t('Installed as Omarchy theme: {name}', {name: slug})
                    : t('Exported to {path}', {path})
            );
            if (unusable?.length) showToast(unusableMessage(unusable), 6000);
            noteCheckFailed(written.reason);
            onclose();
            exportName = '';
            installToOmarchy = false;
        } catch (e: any) {
            showToast(e?.message || t('Export failed'));
        } finally {
            busy = false;
        }
    }
</script>

{#snippet checkbox(label: string, checked: boolean, toggle: () => void)}
    <button
        type="button"
        role="checkbox"
        aria-checked={checked}
        class="text-fg-secondary hover:text-fg-primary flex h-[26px] items-center gap-2 text-start text-[12px] transition-colors"
        onclick={toggle}
    >
        <span
            class="text-accent-fg flex h-3.5 w-3.5 shrink-0 items-center justify-center border transition-colors
                {checked ? 'bg-accent border-accent' : 'border-border-focus'}"
        >
            {#if checked}
                <svg
                    class="h-2.5 w-2.5"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="3.5"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"><path d="M20 6 9 17l-5-5"></path></svg
                >
            {/if}
        </span>
        <span>{label}</span>
    </button>
{/snippet}

<Modal
    open={open && !getWriteError()}
    onclose={close}
    onenter={handleExport}
    bare
    label={t('Export theme')}
    panelClass="flex w-[460px] max-h-[85vh] flex-col"
>
    <DialogHeader title={t('Export theme')} onclose={close} />
    <div
        class="flex min-h-0 flex-col gap-[18px] overflow-y-auto px-5 py-[18px]"
    >
        <label class="flex flex-col gap-1.5">
            <span class="text-fg-secondary text-[12px] font-medium"
                >{t('Theme name')}</span
            >
            <input
                bind:this={exportNameInput}
                type="text"
                class="bg-bg-primary border-border text-fg-primary focus:border-accent h-[34px] border px-2.5 text-[13px] outline-none transition-colors"
                placeholder={t('e.g. Midnight Aurora')}
                bind:value={exportName}
            />
        </label>
        <div
            class="text-fg-secondary flex flex-col gap-2.5 text-[12px] leading-relaxed"
            aria-live="polite"
        >
            <p>
                {format === 'theme.toml'
                    ? t(
                          'Exports theme.toml, with a colors.toml for older Omarchy.'
                      )
                    : t(
                          'Exports colors.toml. Omarchy makes the app themes when you apply it.'
                      )}
            </p>
            {#if view.plan}
                <PlanNotices plan={view.plan} onclear={clearSettings} />
            {/if}
            {#if request?.settings.selectedNeovimConfig}
                <p>{t('The Neovim colorscheme is not added to exports.')}</p>
            {/if}
            {#if oneModeWallpapers}
                <p>
                    {t(
                        'Wallpapers for one mode only are left out on your Omarchy.'
                    )}
                </p>
            {/if}
            {#if view.failed}
                <WarningNote alert>
                    {t('Couldn’t check what would be written. Try again.')}
                    <button
                        type="button"
                        class="mt-1 block min-h-6 underline underline-offset-2"
                        onclick={() =>
                            view.load(exportName.trim(), captureApplyRequest())}
                        >{t('Try again')}</button
                    >
                </WarningNote>
            {/if}
        </div>
        {@render checkbox(
            t('Install as Omarchy theme'),
            installToOmarchy,
            () => (installToOmarchy = !installToOmarchy)
        )}
    </div>
    <DialogFooter>
        <button
            type="button"
            class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-8 px-3.5 text-[12px] transition-colors"
            onclick={close}>{t('Cancel')}</button
        >
        <button
            type="button"
            class="bg-accent text-accent-fg hover:bg-accent-hover focus-visible:outline-fg-primary h-8 px-4 text-[12px] font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 disabled:opacity-50"
            onclick={handleExport}
            disabled={!exportName.trim() ||
                busy ||
                view.checking ||
                view.failed}
            >{view.checking ? t('Checking…') : t('Export')}</button
        >
    </DialogFooter>
</Modal>
