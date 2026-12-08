<script lang="ts" generics="T extends string">
    import Icon, {type IconName} from './Icon.svelte';
    // Bordered segmented control: palette mode, color model, card size.
    // The active option gets the elevated surface; the rest stay dimmed.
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
        options: readonly {value: T; label: string; title?: string; icon?: IconName}[];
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
    aria-label={label}
    title={label}
>
    {#each options as opt}
        <button
            type="button"
            class="flex items-center justify-center gap-1.5 transition-colors duration-100
                {size === 'sm' ? 'h-5 px-2' : 'h-[22px] px-3'}
                {mono
                ? 'font-mono text-[10px] font-semibold'
                : 'text-[11.5px] font-medium'}
                {value === opt.value
                ? 'bg-bg-elevated text-fg-primary'
                : 'text-fg-dimmed hover:text-fg-secondary'} {fill
                ? 'flex-1'
                : ''} {itemClass}"
            aria-pressed={value === opt.value}
            title={opt.title}
            onclick={() => onchange(opt.value)}
            >{#if opt.icon}<Icon name={opt.icon} size="h-3 w-3" />{/if}{opt.label}</button
        >
    {/each}
</div>
