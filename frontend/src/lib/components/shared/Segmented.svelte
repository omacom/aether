<script lang="ts" generics="T extends string">
    import {t} from '$lib/i18n/i18n.svelte';

    // Bordered segmented control: palette mode, color model, card size.
    // The active option gets the elevated surface; the rest stay dimmed.
    // Labels can be English text marked with N_() or translated text.
    let {
        options,
        value,
        onchange,
        size = 'md',
        mono = false,
        label,
        itemClass = '',
        fill = false,
    }: {
        options: readonly {value: T; label: string; title?: string}[];
        value: T;
        onchange: (value: T) => void;
        size?: 'sm' | 'md';
        mono?: boolean;
        label?: string;
        itemClass?: string;
        // Equal-width options that fill the row.
        fill?: boolean;
    } = $props();
</script>

<div
    class="border-border flex gap-[2px] border p-[2px] {fill
        ? 'w-full'
        : 'shrink-0'}"
    role="group"
    aria-label={label && t(label)}
    title={label && t(label)}
>
    {#each options as opt}
        <button
            type="button"
            class="flex items-center justify-center transition-colors duration-100
                {size === 'sm' ? 'h-5 px-2' : 'h-[22px] px-3'}
                {mono
                ? 'font-mono text-[10px] font-semibold'
                : 'text-[11.5px] font-medium'}
                {value === opt.value
                ? 'bg-bg-elevated text-fg-primary'
                : 'text-fg-secondary hover:text-fg-primary'} {fill
                ? 'flex-1'
                : ''} {itemClass}"
            aria-pressed={value === opt.value}
            title={opt.title && t(opt.title)}
            onclick={() => onchange(opt.value)}>{t(opt.label)}</button
        >
    {/each}
</div>
