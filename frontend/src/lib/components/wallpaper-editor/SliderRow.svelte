<script lang="ts">
    import {t} from '$lib/i18n/i18n.svelte';

    // One adjustment slider. The value at the right is a button that resets
    // the slider. A slider that can go below its default shows the change
    // from the default with a sign, for example +20.
    let {
        label,
        value,
        defaultValue,
        min,
        max,
        step = 1,
        raw = false,
        disabled = false,
        title,
        onchange,
    }: {
        label: string;
        value: number;
        defaultValue: number;
        min: number;
        max: number;
        step?: number;
        // Show the stored value, with no sign.
        raw?: boolean;
        disabled?: boolean;
        title?: string;
        onchange: (value: number) => void;
    } = $props();

    let changed = $derived(value !== defaultValue);
    let signed = $derived(!raw && min < defaultValue);
    let text = $derived.by(() => {
        if (!signed) return String(value);
        const delta = value - defaultValue;
        return delta > 0 ? `+${delta}` : String(delta);
    });
</script>

<div class="py-1">
    <div class="flex h-6 items-center justify-between gap-2">
        <span class="text-fg-secondary text-[12px]" {title}>{label}</span>
        <button
            type="button"
            class="hover:bg-bg-hover min-w-[36px] px-1 text-end font-mono text-[11px] tabular-nums transition-colors {changed
                ? 'text-accent'
                : 'text-fg-secondary'}"
            onclick={() => onchange(defaultValue)}
            aria-label={t('Reset {name}', {name: label})}
            title={t('Reset to default')}><span dir="ltr">{text}</span></button
        >
    </div>
    <input
        type="range"
        dir="ltr"
        class="w-full cursor-pointer disabled:cursor-default disabled:opacity-40"
        aria-label={label}
        {disabled}
        {min}
        {max}
        {step}
        {value}
        oninput={e => onchange(parseFloat(e.currentTarget.value))}
        ondblclick={() => onchange(defaultValue)}
    />
</div>
