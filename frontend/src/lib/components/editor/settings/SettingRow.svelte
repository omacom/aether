<script lang="ts">
    import type {Snippet} from 'svelte';
    import CloseIcon from '$lib/components/shared/CloseIcon.svelte';
    import {t} from '$lib/i18n/i18n.svelte';
    import type {Status} from './status';

    let {
        id,
        label,
        status,
        clearable = false,
        onclear,
        children,
        below,
    }: {
        id: string;
        label: string;
        status: Status;
        clearable?: boolean;
        onclear?: () => void;
        // The control line.
        children: Snippet;
        below?: Snippet;
    } = $props();
</script>

<div class="pb-[3px] pt-1.5" data-setting-row={id}>
    <div
        class="flex min-h-[19px] flex-wrap items-baseline justify-between gap-x-2.5"
    >
        <span class="text-fg-primary text-[12.5px] font-medium">{label}</span>
        <span
            id="{id}-status"
            class="text-fg-secondary ms-auto flex min-w-0 max-w-full flex-wrap items-baseline justify-end gap-x-1.5 text-end text-[11.5px]"
        >
            {#if status.warn}
                <span
                    class="bg-warning h-1.5 w-1.5 shrink-0 self-center"
                    aria-hidden="true"
                ></span>
            {/if}
            {#each status.parts as part, i (i)}
                {#if i > 0}<span aria-hidden="true">·</span>{/if}
                <span
                    class="flex min-w-0 max-w-full items-baseline gap-[0.3em]"
                >
                    <span>{part.before.trim()}</span>
                    {#if part.code !== undefined}
                        <code
                            class="min-w-0 truncate font-mono text-[11px]"
                            dir="ltr"
                            title={part.code}>{part.code}</code
                        >
                    {/if}
                    {#if part.after?.trim()}<span>{part.after.trim()}</span
                        >{/if}
                </span>
            {/each}
        </span>
    </div>
    <div class="flex min-h-[30px] items-center gap-2.5">
        {@render children()}
        <!-- The place stays when there is nothing to clear, so no row moves. -->
        <button
            type="button"
            class="text-fg-secondary hover:bg-bg-hover hover:text-fg-primary flex h-[26px] w-[26px] shrink-0 items-center justify-center {clearable
                ? ''
                : 'invisible'}"
            aria-label={t('Clear {setting}', {setting: label})}
            title={t('Clear (Delete)')}
            data-clear
            onclick={onclear}
        >
            <CloseIcon size="h-[13px] w-[13px]" />
        </button>
    </div>
    {@render below?.()}
</div>
