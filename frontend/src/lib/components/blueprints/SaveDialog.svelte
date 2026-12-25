<script lang="ts">
    import {onDestroy} from 'svelte';
    import type * as main from '../../../../bindings/aether/models';
    import {showToast} from '$lib/stores/ui.svelte';
    import {
        getPalette,
        getLockedColors,
        getWallpaperPath,
        getWallpaperBlur,
        getLightMode,
        getAdditionalImages,
        getExtendedColors,
        getNativeColors,
        getAppOverrides,
        getAdjustments,
    } from '$lib/stores/theme.svelte';
    import Modal from '$lib/components/shared/Modal.svelte';
    import DialogFooter from '$lib/components/shared/DialogFooter.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    let {
        open = true,
        onclose,
        onsave,
    }: {
        open?: boolean;
        onclose: () => void;
        onsave: (name: string) => void;
    } = $props();
    let name = $state('');
    let isSaving = $state(false);
    let showOverrideConfirm = $state(false);
    let nameInput = $state<HTMLInputElement | null>(null);
    let attemptedSubmit = $state(false);
    let pendingSave = $state.raw<main.SaveBlueprintRequest | null>(null);
    let requestId = 0;

    $effect(() => {
        if (!open) {
            requestId++;
            pendingSave = null;
            showOverrideConfirm = false;
            isSaving = false;
        }
    });
    onDestroy(() => requestId++);

    $effect(() => {
        if (open && !showOverrideConfirm) nameInput?.focus();
    });

    let nameError = $derived(
        attemptedSubmit && !name.trim() ? t('Theme name is required') : ''
    );

    // Esc/backdrop dismissal goes through Modal's onclose, which we override
    // to step back from the override-confirm sub-panel before fully closing.
    function handleClose() {
        if (isSaving) return;
        if (showOverrideConfirm) {
            showOverrideConfirm = false;
            pendingSave = null;
        } else {
            onclose();
        }
    }

    function handleEnter() {
        if (!showOverrideConfirm) handleSave();
    }

    async function handleSave() {
        if (!open || isSaving || showOverrideConfirm) return;
        attemptedSubmit = true;
        if (!name.trim()) {
            nameInput?.focus();
            return;
        }
        isSaving = true;
        const id = ++requestId;
        // The existence check and any explicit override must use this exact payload.
        const request: main.SaveBlueprintRequest = {
            name: name.trim(),
            palette: [...getPalette()],
            wallpaperPath: getWallpaperPath(),
            wallpaperBlur: getWallpaperBlur(),
            lightMode: getLightMode(),
            additionalImages: [...getAdditionalImages()],
            lockedColors: Object.keys(getLockedColors())
                .map(Number)
                .filter(index => getLockedColors()[index]),
            extendedColors: {...getExtendedColors()},
            nativeColors: {...getNativeColors()},
            appOverrides: Object.fromEntries(
                Object.entries(getAppOverrides()).map(([app, colors]) => [
                    app,
                    {...colors},
                ])
            ),
            adjustments: {...getAdjustments()},
        } as unknown as main.SaveBlueprintRequest;
        pendingSave = request;
        try {
            const {BlueprintExists} = await import(
                '../../../../bindings/aether/app'
            );
            if (id !== requestId || !open) return;
            const exists = await BlueprintExists(request.name);
            if (id !== requestId || !open) return;
            if (exists) {
                showOverrideConfirm = true;
                return;
            }
            await doSave(request, id);
        } catch {
            if (id === requestId) showToast(t('Failed to save'));
        } finally {
            if (id === requestId) isSaving = false;
        }
    }

    async function handleOverride() {
        if (!open || isSaving || !showOverrideConfirm || !pendingSave) return;
        isSaving = true;
        await doSave(pendingSave, ++requestId);
    }

    async function doSave(request: main.SaveBlueprintRequest, id: number) {
        try {
            const {SaveBlueprint} = await import(
                '../../../../bindings/aether/app'
            );
            if (id !== requestId || !open) return;
            await SaveBlueprint(request);
            if (id !== requestId || !open) return;
            pendingSave = null;
            showOverrideConfirm = false;
            showToast(t('Saved: {name}', {name: request.name}));
            onsave(request.name);
        } catch {
            if (id === requestId) showToast(t('Failed to save'));
        } finally {
            if (id === requestId) isSaving = false;
        }
    }
</script>

<Modal
    {open}
    onclose={handleClose}
    onenter={handleEnter}
    z="z-40"
    bare
    panelClass="w-[420px]"
    label={showOverrideConfirm
        ? t('Override existing theme')
        : t('Save blueprint')}
>
    <div class="flex h-1.5" dir="ltr" aria-hidden="true">
        {#each getPalette() as color}
            <span class="flex-1" style:background-color={color}></span>
        {/each}
    </div>
    {#if showOverrideConfirm}
        <div class="px-5 pb-5 pt-[18px]">
            <h3 class="text-fg-primary mb-1 text-[14px] font-semibold">
                {t('Override existing theme?')}
            </h3>
            <p class="text-fg-dimmed text-[12px] leading-relaxed">
                {t('A theme named "{name}" already exists.', {
                    name: pendingSave?.name ?? '',
                })}
            </p>
        </div>
        <DialogFooter>
            <button
                type="button"
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-8 px-3.5 text-[12px] transition-colors disabled:opacity-50"
                disabled={isSaving}
                onclick={handleClose}>{t('Cancel')}</button
            >
            <button
                type="button"
                class="bg-accent hover:bg-accent-hover text-accent-fg h-8 px-4 text-[12px] font-semibold transition-colors disabled:opacity-50"
                onclick={handleOverride}
                disabled={isSaving}
                >{isSaving ? t('Saving...') : t('Override')}</button
            >
        </DialogFooter>
    {:else}
        <div class="flex flex-col gap-3.5 px-5 pb-5 pt-[18px]">
            <div>
                <h3 class="text-fg-primary mb-1 text-[14px] font-semibold">
                    {t('Save blueprint')}
                </h3>
                <p class="text-fg-secondary text-[12px] leading-relaxed">
                    {t(
                        'Save the palette, adjustments, app overrides and wallpaper in the Library. Your desktop stays the same.'
                    )}
                </p>
            </div>
            <label class="flex flex-col gap-1.5">
                <span class="text-fg-secondary text-[12px] font-medium"
                    >{t('Theme name')}</span
                >
                <input
                    bind:this={nameInput}
                    type="text"
                    class="bg-bg-primary text-fg-primary h-[34px] border px-2.5 text-[13px] outline-none disabled:opacity-60 {nameError
                        ? 'border-destructive'
                        : 'border-border focus:border-accent'}"
                    placeholder={t('e.g. Midnight Aurora')}
                    bind:value={name}
                    disabled={isSaving}
                    aria-invalid={!!nameError}
                    aria-describedby={nameError ? 'save-name-error' : undefined}
                />
            </label>
            {#if nameError}
                <p
                    id="save-name-error"
                    class="text-destructive -mt-2 text-[11px]"
                >
                    {nameError}
                </p>
            {/if}
        </div>
        <DialogFooter>
            <button
                type="button"
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary h-8 px-3.5 text-[12px] transition-colors disabled:opacity-50"
                disabled={isSaving}
                onclick={handleClose}>{t('Cancel')}</button
            >
            <button
                type="button"
                class="bg-accent hover:bg-accent-hover text-accent-fg h-8 px-4 text-[12px] font-semibold transition-colors disabled:opacity-50"
                onclick={handleSave}
                disabled={!name.trim() || isSaving}
                >{isSaving ? t('Saving...') : t('Save')}</button
            >
        </DialogFooter>
    {/if}
</Modal>
