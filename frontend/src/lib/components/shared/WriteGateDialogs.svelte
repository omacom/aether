<script lang="ts">
    import {tick} from 'svelte';
    import Modal from './Modal.svelte';
    import DialogHeader from './DialogHeader.svelte';
    import DialogFooter from './DialogFooter.svelte';
    import {
        answerWriteQuestion,
        getWriteError,
        getWriteQuestion,
        type WriteQuestion,
    } from '$lib/stores/writeGate.svelte';
    import {
        dismissWriteError,
        showFailedSetting,
    } from '$lib/actions/themeActions';
    import {showToast} from '$lib/stores/ui.svelte';
    import {t, splitAt, formatNumber} from '$lib/i18n/i18n.svelte';
    import {
        appList,
        fileList,
        settingLabel,
        settingList,
    } from '$lib/utils/themeText';

    // The question before a write and the refusal after one. Mounted once. The
    // question wins, because a write waits for its answer.
    let question = $derived(getWriteQuestion());
    let error = $derived(question ? null : getWriteError());
    let recovery = $derived(error?.code === 'recovery-full' ? error : null);
    let unsafe = $derived(error?.code === 'unsafe-edit' ? error : null);
    // Omarchy did not read the theme.toml of a theme that had none.
    let refused = $derived(error?.code === 'refused-new' ? error : null);
    let setting = $derived(
        [unsafe?.section, unsafe?.key].filter(Boolean).join('.')
    );

    // One reason names itself in the title. More share one dialog.
    let only = $derived(
        question?.asks.length === 1 ? question.asks[0] : undefined
    );

    function questionTitle(q: WriteQuestion): string {
        if (only === 'ignored-picks')
            return t('{apps} colors will be ignored', {
                apps: appList(q.plan.ignoredPicks),
            });
        if (only === 'missing-files') return t('Some files are gone');
        if (only === 'settings-left-out')
            return t('Some settings will be left out');
        return t('Before you apply');
    }

    let title = $derived(
        question
            ? questionTitle(question)
            : recovery
              ? t('The recovery folder is full')
              : t('Nothing was saved')
    );

    let confirmLabel = $derived(
        only === 'missing-files' || only === 'settings-left-out'
            ? t('Apply without them')
            : t('Apply anyway')
    );

    let primary = $state<HTMLButtonElement | null>(null);

    // A question of live apply comes up by itself, while the user types or
    // drags, so no button gets the focus and a stray Enter does nothing.
    $effect(() => {
        const button = primary;
        if (button && !question?.live) void tick().then(() => button.focus());
    });

    let unsafeText = $derived(
        splitAt(
            unsafe?.line
                ? t(
                      'Aether couldn’t safely change {setting} in this theme’s theme.toml (line {n}). Your theme folder is as it was, and your edits are still here.',
                      {n: formatNumber(unsafe.line)}
                  )
                : t(
                      'Aether couldn’t safely change {setting} in this theme’s theme.toml. Your theme folder is as it was, and your edits are still here.'
                  ),
            '{setting}'
        )
    );

    async function copyPath(path: string) {
        try {
            await navigator.clipboard.writeText(path);
            showToast(t('Folder path copied'));
        } catch {
            showToast(t('Couldn’t copy the folder path'));
        }
    }

    function close() {
        if (question) answerWriteQuestion('cancel');
        else dismissWriteError();
    }

    const quiet =
        'text-fg-secondary hover:bg-bg-hover hover:text-fg-primary min-h-8 px-3.5 text-[12px] transition-colors';
    const solid =
        'bg-accent hover:bg-accent-hover text-accent-fg focus-visible:outline-fg-primary focus-visible:outline-2 focus-visible:outline-offset-2 min-h-8 px-4 text-[12px] font-semibold transition-colors';
</script>

<Modal
    open={!!question || !!recovery || !!unsafe || !!refused}
    onclose={close}
    z="z-[60]"
    bare
    panelClass="flex max-h-[85vh] w-[440px] flex-col"
    label={title}
    describedby="write-gate-body"
>
    <DialogHeader {title} onclose={close} />
    <div
        id="write-gate-body"
        class="text-fg-secondary flex min-h-0 flex-col gap-2.5 overflow-y-auto px-5 py-[18px] text-[12px] leading-relaxed [overflow-wrap:anywhere]"
    >
        {#if question}
            {#if only === 'ignored-picks'}
                <p>
                    {question.canClearSettings
                        ? t(
                              'Omarchy can’t use app colors in a theme with window settings. Clear them to keep your app colors.'
                          )
                        : t(
                              'Omarchy can’t use app colors in this theme. Your picks stay in the editor.'
                          )}
                </p>
            {:else}
                {#if question.asks.includes('ignored-picks')}
                    <p>
                        {t('Omarchy will ignore these app colors: {apps}.', {
                            apps: appList(question.plan.ignoredPicks),
                        })}
                        {#if question.canClearSettings}
                            {t(
                                'Clearing the window settings makes them work again.'
                            )}
                        {/if}
                    </p>
                {/if}
                {#if question.asks.includes('settings-left-out')}
                    <p>
                        {t(
                            'Your Omarchy can’t use these settings, so they are left out: {list}.',
                            {list: settingList(question.plan.lookLeftOut)}
                        )}
                    </p>
                {/if}
                {#if question.asks.includes('missing-files')}
                    <p>
                        {t('These files are gone: {files}.', {
                            files: fileList(question.plan.missing),
                        })}
                    </p>
                {/if}
            {/if}
            {#if question.live}
                <p>{t('Cancel turns live apply off.')}</p>
            {/if}
        {:else if recovery}
            <p class="text-fg-primary">
                {t('Nothing was changed, and your edits are still here.')}
            </p>
            <p>
                {t(
                    'Before Aether replaces a file it didn’t make, it keeps a copy in the recovery folder. That folder has reached its 1 GB limit.'
                )}
            </p>
            <p>
                {t(
                    'Empty it, or move your own files out of the theme folder. Then try again.'
                )}
            </p>
            <p
                class="bg-bg-primary border-border text-fg-primary select-text border px-2.5 py-2 font-mono text-[11.5px]"
                dir="ltr"
            >
                {recovery.path}
            </p>
            {#if recovery.liveOff}
                <p>{t('Live apply is off.')}</p>
            {/if}
        {:else if refused}
            <p>
                {t(
                    'Omarchy couldn’t read the new theme.toml, so nothing was saved. Your edits are still here.'
                )}
            </p>
            {#if refused.liveOff}
                <p>{t('Live apply is off.')}</p>
            {/if}
        {:else if unsafe}
            <p>
                {#if setting}
                    {unsafeText[0]}<strong class="text-fg-primary font-semibold"
                        >{settingLabel(setting)}</strong
                    >{unsafeText[1]}
                {:else}
                    {t(
                        'Aether couldn’t safely change this theme’s theme.toml. Your theme folder is as it was, and your edits are still here.'
                    )}
                {/if}
            </p>
            {#if unsafe.liveOff}
                <p>{t('Live apply is off.')}</p>
            {/if}
        {/if}
    </div>
    <DialogFooter>
        {#if question}
            {#if question.canClearSettings}
                <button
                    type="button"
                    class="{quiet} -ms-3.5 me-auto"
                    onclick={() => answerWriteQuestion('clear-settings')}
                    >{t('Clear window settings')}</button
                >
            {/if}
            <!-- The two stay together when a long label wraps the row. -->
            <div class="flex items-center gap-2">
                <button type="button" class={quiet} onclick={close}
                    >{t('Cancel')}</button
                >
                <button
                    type="button"
                    bind:this={primary}
                    class={solid}
                    onclick={() => answerWriteQuestion('continue')}
                    >{confirmLabel}</button
                >
            </div>
        {:else if recovery}
            <button
                type="button"
                class={quiet}
                onclick={() => copyPath(recovery.path!)}
                >{t('Copy folder path')}</button
            >
            <button
                type="button"
                bind:this={primary}
                class={solid}
                onclick={close}>{t('Close')}</button
            >
        {:else if setting}
            <button type="button" class={quiet} onclick={close}
                >{t('Close')}</button
            >
            <button
                type="button"
                bind:this={primary}
                class={solid}
                onclick={showFailedSetting}>{t('Show setting')}</button
            >
        {:else}
            <button
                type="button"
                bind:this={primary}
                class={solid}
                onclick={close}>{t('Close')}</button
            >
        {/if}
    </DialogFooter>
</Modal>
