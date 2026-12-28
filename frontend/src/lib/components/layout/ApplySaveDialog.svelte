<script lang="ts">
    import {onDestroy, tick, untrack} from 'svelte';
    import {getWallpaperPath} from '$lib/stores/theme.svelte';
    import {
        captureApplyRequest,
        saveAndApplyTheme,
        undoAction,
    } from '$lib/actions/themeActions';
    import {showSettingsCleared} from '$lib/actions/writeGate';
    import {getApplySaveUpdateTarget} from '$lib/stores/ui.svelte';
    import {getWriteError} from '$lib/stores/writeGate.svelte';
    import {clearAllSettings} from '$lib/stores/themeDocument.svelte';
    import {PlanView} from './outputPlan.svelte';
    import PlanNotices from '$lib/components/shared/PlanNotices.svelte';
    import WarningNote from '$lib/components/shared/WarningNote.svelte';
    import Modal from '$lib/components/shared/Modal.svelte';
    import DialogFooter from '$lib/components/shared/DialogFooter.svelte';
    import {t, splitAt} from '$lib/i18n/i18n.svelte';

    let {open, onclose}: {open: boolean; onclose: () => void} = $props();
    let name = $state('');
    let busy = $state(false);
    let error = $state('');
    let nameInput = $state<HTMLInputElement | null>(null);
    let pending = $state.raw<{
        name: string;
        request: ReturnType<typeof captureApplyRequest>;
    } | null>(null);
    let cancelButton = $state<HTMLButtonElement | null>(null);
    // True when `Apply theme` opened the dialog at the update step (C7).
    let direct = $state(false);
    const view = new PlanView();
    let revision = 0;
    let opened = false;
    // The plan of the name field, after the user stops typing.
    const NAME_DELAY_MS = 300;
    let nameTimer: ReturnType<typeof setTimeout> | undefined;
    const validName = (value: string) =>
        /^[a-z0-9][a-z0-9-]{0,63}$/.test(value);

    function suggestedName() {
        const base = (getWallpaperPath().split(/[\\/]/).pop() ?? '').replace(
            /\.[^.]+$/,
            ''
        );
        const suggestion = base
            .toLowerCase()
            .replace(/[^a-z0-9]+/g, '-')
            .replace(/^-+|-+$/g, '')
            .slice(0, 64);
        return validName(suggestion) ? suggestion : 'theme';
    }

    $effect(() => {
        if (!open) {
            opened = false;
            revision++;
            clearTimeout(nameTimer);
            untrack(() => view.reset());
            name = '';
            pending = null;
            direct = false;
            busy = false;
            error = '';
        } else {
            if (!opened) {
                opened = true;
                untrack(start);
            }
            if (!pending) nameInput?.focus();
        }
    });
    onDestroy(() => {
        revision++;
        clearTimeout(nameTimer);
    });

    function start() {
        const target = getApplySaveUpdateTarget();
        const request = captureApplyRequest();
        name = target?.name ?? suggestedName();
        if (!target) {
            void view.load(name, request);
            return;
        }
        view.adopt(target.name, request, target.plan);
        // A folder that Aether did not make needs another name, not an update.
        if (target.plan.updatesFolder !== 'unmanaged') {
            direct = true;
            showUpdateStep({name: target.name, request});
        }
    }

    // The update step starts on the safe button, so a second Enter does not
    // confirm it.
    function showUpdateStep(candidate: NonNullable<typeof pending>) {
        pending = candidate;
        void tick().then(() => cancelButton?.focus());
    }

    function typed() {
        name = name.replace(/[^a-zA-Z0-9-]/g, '').toLowerCase();
        error = '';
        // The refusal was about the old name.
        if (view.plan?.updatesFolder === 'unmanaged') view.reset();
        clearTimeout(nameTimer);
        nameTimer = setTimeout(() => {
            if (open && !busy && !pending && validName(name))
                void view.load(name, captureApplyRequest());
        }, NAME_DELAY_MS);
    }

    function retry() {
        const candidate = pending ?? {
            name: name.trim().toLowerCase(),
            request: captureApplyRequest(),
        };
        void view.load(candidate.name, candidate.request);
    }

    function clearSettings() {
        if (!clearAllSettings()) return;
        showSettingsCleared(undoAction);
        const request = captureApplyRequest();
        if (pending) pending = {name: pending.name, request};
        void view.load(pending?.name ?? name, request);
    }

    function handleClose() {
        if (busy) return;
        if (pending && !direct) {
            pending = null;
            error = '';
        } else {
            onclose();
        }
    }

    function chooseAnotherName() {
        pending = null;
        direct = false;
        error = '';
        void tick().then(() => nameInput?.select());
    }

    async function save(updateExisting = false) {
        if (!open || busy || view.checking || (!updateExisting && pending))
            return;
        const candidate = pending ?? {
            name: name.trim().toLowerCase(),
            request: captureApplyRequest(),
        };
        if (!validName(candidate.name)) {
            nameInput?.focus();
            return;
        }
        clearTimeout(nameTimer);
        const id = ++revision;
        busy = true;
        error = '';
        try {
            let loaded = await view.load(candidate.name, candidate.request);
            if (!open || id !== revision || !loaded.ok) return;
            // A new notice is shown first. The next press confirms it.
            if (!loaded.seen) return;
            if (!updateExisting) {
                const {ThemeFolderExists} = await import(
                    '../../../../bindings/aether/app'
                );
                const exists = await ThemeFolderExists(candidate.name);
                if (!open || id !== revision) return;
                if (exists) {
                    loaded = await view.load(
                        candidate.name,
                        candidate.request,
                        true
                    );
                    if (!open || id !== revision || !loaded.ok) return;
                    if (loaded.plan?.updatesFolder !== 'unmanaged')
                        showUpdateStep(candidate);
                    return;
                }
            }
            if (!open || id !== revision) return;
            if (loaded.plan?.updatesFolder === 'unmanaged') return;
            const saved = await saveAndApplyTheme(
                candidate.name,
                updateExisting,
                candidate.request,
                loaded.plan
            );
            if (!open || id !== revision) return;
            // `Nothing was saved` has its own dialog, which replaces this one.
            if (saved || getWriteError()) onclose();
            else
                error = t(
                    'Could not save the theme. Check the error message and try again.'
                );
        } catch (failure: unknown) {
            if (id === revision)
                error =
                    failure instanceof Error
                        ? failure.message
                        : String(failure);
        } finally {
            if (id === revision) busy = false;
        }
    }

    let unmanaged = $derived(
        !pending && view.plan?.updatesFolder === 'unmanaged'
    );
    let primaryLabel = $derived(
        view.checking
            ? t('Checking…')
            : busy
              ? t('Please wait…')
              : pending
                ? t('Update and Apply')
                : t('Save and Apply')
    );
    let current = $derived(open ? captureApplyRequest() : null);
    let bothPalettes = $derived(
        !current?.otherMode
            ? ''
            : current.lightMode
              ? t('Saves both palettes. Omarchy switches to light mode.')
              : t('Saves both palettes. Omarchy switches to dark mode.')
    );

    // The folder name sits inside the sentence.
    let exists = $derived(
        splitAt(
            t(
                'A theme folder named {name} already exists. Update this folder and apply the captured theme?'
            ),
            '{name}'
        )
    );
</script>

<Modal
    open={open && !getWriteError()}
    onclose={handleClose}
    onenter={() => {
        if (!pending) void save();
    }}
    bare
    panelClass="flex max-h-[85vh] w-[420px] flex-col"
    label={pending ? t('Update theme folder') : t('Save theme folder')}
>
    <div
        class="flex min-h-0 flex-col gap-3.5 overflow-y-auto px-5 pb-5 pt-[18px]"
    >
        <div>
            <h3 class="text-fg-primary mb-1 text-[14px] font-semibold">
                {pending ? t('Update theme folder') : t('Save theme folder')}
            </h3>
            {#if pending}
                <p
                    class="text-fg-secondary text-[12px] leading-relaxed [overflow-wrap:anywhere]"
                >
                    {exists[0]}<strong
                        class="text-fg-primary font-semibold"
                        dir="ltr">{pending.name}</strong
                    >{exists[1]}
                </p>
            {:else}
                <p class="text-fg-secondary text-[12px] leading-relaxed">
                    {t(
                        'Aether saves this theme in an Omarchy folder and applies it to your desktop.'
                    )}
                </p>
            {/if}
        </div>
        {#if !pending}
            <label class="flex flex-col gap-1.5">
                <span class="text-fg-secondary text-[12px] font-medium"
                    >{t('Folder name')}</span
                >
                <input
                    bind:this={nameInput}
                    bind:value={name}
                    type="text"
                    dir="ltr"
                    maxlength="64"
                    class="bg-bg-primary text-fg-primary h-[34px] border px-2.5 font-mono text-[13px] outline-none disabled:opacity-60 {unmanaged ||
                    (name && !validName(name))
                        ? 'border-destructive'
                        : 'border-border focus:border-accent'}"
                    oninput={typed}
                    aria-label={t('Theme folder name')}
                    aria-invalid={unmanaged || undefined}
                    disabled={busy}
                />
                <span class="text-fg-secondary text-[11.5px]"
                    >{t(
                        'Start with a letter or digit. Use lowercase letters, digits and hyphens.'
                    )}</span
                >
            </label>
        {/if}
        <div
            class="text-fg-secondary flex flex-col gap-2.5 text-[12px] leading-relaxed empty:hidden"
            aria-live="polite"
        >
            {#if unmanaged}
                <WarningNote alert>
                    {t(
                        'Aether didn’t make the folder {name}, so it won’t change it. Choose another name.',
                        {name: name.trim()}
                    )}
                </WarningNote>
            {/if}
            {#if pending && view.plan?.updatesFolder === 'replaces-settings'}
                <WarningNote>
                    {t(
                        'Its theme.toml is not the one you are editing. Its settings will be replaced.'
                    )}
                </WarningNote>
            {/if}
            {#if bothPalettes}<p>{bothPalettes}</p>{/if}
            {#if view.plan}
                <PlanNotices plan={view.plan} onclear={clearSettings} />
            {/if}
            {#if view.failed}
                <WarningNote alert>
                    {t('Couldn’t check what would be written. Try again.')}
                    <button
                        type="button"
                        class="mt-1 block min-h-6 underline underline-offset-2"
                        onclick={retry}>{t('Try again')}</button
                    >
                </WarningNote>
            {/if}
        </div>
        {#if error}<p class="text-destructive text-[12px]" role="alert">
                {error}
            </p>{/if}
    </div>
    <DialogFooter>
        {#if pending && direct}
            <button
                type="button"
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary -ms-3.5 me-auto min-h-8 px-3.5 text-[12px] transition-colors disabled:opacity-50"
                onclick={chooseAnotherName}
                disabled={busy}>{t('Choose another name')}</button
            >
        {/if}
        <div class="flex items-center gap-2">
            <button
                type="button"
                bind:this={cancelButton}
                class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary min-h-8 px-3.5 text-[12px] transition-colors disabled:opacity-50"
                onclick={handleClose}
                disabled={busy}
                >{pending && !direct ? t('Back') : t('Cancel')}</button
            >
            <button
                type="button"
                class="bg-accent hover:bg-accent-hover text-accent-fg focus-visible:outline-fg-primary min-h-8 px-4 text-[12px] font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 disabled:opacity-50"
                onclick={() => save(!!pending)}
                disabled={busy ||
                    view.checking ||
                    view.failed ||
                    unmanaged ||
                    (!pending && !validName(name))}>{primaryLabel}</button
            >
        </div>
    </DialogFooter>
</Modal>
