<script lang="ts">
    import WarningNote from './WarningNote.svelte';
    import {t, splitAt} from '$lib/i18n/i18n.svelte';
    import {
        appList,
        fileList,
        leftOutList,
        settingList,
    } from '$lib/utils/themeText';
    import type {OutputPlan} from '$lib/types/themeToml';

    // What a save or export does beyond the obvious. Only the true lines show.
    let {
        plan,
        onclear,
    }: {
        plan: OutputPlan;
        // `Clear window settings`, when that makes the ignored picks work.
        onclear?: () => void;
    } = $props();

    let ignored = $derived(
        splitAt(t('Omarchy will ignore these app colors: {apps}.'), '{apps}')
    );
</script>

{#if plan.ignoredPicks.length}
    <WarningNote>
        <p>
            {ignored[0]}<strong class="font-semibold"
                >{appList(plan.ignoredPicks)}</strong
            >{ignored[1]}
        </p>
        {#if plan.lookOnly && onclear}
            <p class="text-fg-secondary">
                {t('Clearing the window settings makes them work again.')}
            </p>
            <button
                type="button"
                class="text-fg-primary mt-1 min-h-6 underline underline-offset-2"
                onclick={onclear}>{t('Clear window settings')}</button
            >
        {/if}
    </WarningNote>
{/if}
{#if plan.lookLeftOut.length}
    <p>
        {t(
            'Your Omarchy can’t use these settings, so they are left out: {list}.',
            {
                list: settingList(plan.lookLeftOut),
            }
        )}
    </p>
{:else if plan.needsNewer}
    <p>
        {t(
            'Your Omarchy uses colors.toml. The other settings in theme.toml need a newer Omarchy.'
        )}
    </p>
{/if}
{#if plan.leftOut.length}
    <p class="[overflow-wrap:anywhere]">
        {t('This theme came from someone else. A copy leaves out: {items}.', {
            items: leftOutList(plan.leftOut),
        })}
    </p>
{/if}
{#if plan.linksLeftOut?.length}
    <p class="[overflow-wrap:anywhere]">
        {t('Links that point outside the theme are left out: {items}.', {
            items: leftOutList(plan.linksLeftOut),
        })}
    </p>
{/if}
{#if plan.droppedPalette}
    <p>
        {plan.droppedPalette === 'light'
            ? t(
                  'Your Omarchy can’t use a second palette, so the light palette is left out.'
              )
            : t(
                  'Your Omarchy can’t use a second palette, so the dark palette is left out.'
              )}
    </p>
{/if}
{#if plan.unusable?.length}
    <p class="[overflow-wrap:anywhere]">
        {t(
            'These files are not usable pictures or videos, so they are left out: {files}.',
            {files: fileList(plan.unusable)}
        )}
    </p>
{/if}
{#if plan.missing.length}
    <WarningNote>
        {t('These files are gone: {files}.', {files: fileList(plan.missing)})}
    </WarningNote>
{/if}
