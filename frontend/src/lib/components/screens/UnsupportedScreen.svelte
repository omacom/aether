<script lang="ts">
    import {UPDATE_COMMAND} from '$lib/constants/support';

    let {lines}: {lines: string[]} = $props();

    let title = $derived(lines[0] ?? '');
    let detail = $derived(lines[1] ?? '');
    // Line 3 shows the update command in the mono font.
    let hint = $derived.by(() => {
        const text = lines[2] ?? '';
        const at = text.indexOf(UPDATE_COMMAND);
        if (at < 0) return {before: text, code: '', after: ''};
        return {
            before: text.slice(0, at),
            code: UPDATE_COMMAND,
            after: text.slice(at + UPDATE_COMMAND.length),
        };
    });
</script>

<main
    class="bg-bg-primary flex h-screen items-center justify-center overflow-hidden px-6"
>
    <div class="flex max-w-[480px] flex-col gap-2 text-balance text-center">
        <h1
            class="text-fg-primary text-[14px] font-semibold leading-[1.3] tracking-[-0.005em]"
        >
            {title}
        </h1>
        <p class="text-fg-secondary text-[13px] leading-[1.45]">{detail}</p>
        <p class="text-fg-secondary text-[13px] leading-[1.45]">
            {hint.before}{#if hint.code}<code
                    class="text-fg-primary font-mono text-[12px]"
                    >{hint.code}</code
                >{/if}{hint.after}
        </p>
    </div>
</main>
