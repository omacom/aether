<script lang="ts">
    import Modal from './Modal.svelte';
    import DialogHeader from './DialogHeader.svelte';
    import Kbd from './Kbd.svelte';

    let {open, onclose}: {open: boolean; onclose: () => void} = $props();

    const keybindings = [
        {
            group: 'General',
            binds: [
                {keys: 'Ctrl+S', desc: 'Save'},
                {keys: 'Ctrl+Enter', desc: 'Save & apply'},
                {keys: 'Ctrl+Z', desc: 'Undo'},
                {keys: 'Ctrl+Shift+Z', desc: 'Redo'},
                {keys: 'Ctrl+K', desc: 'Shortcuts'},
                {keys: 'Ctrl++', desc: 'Zoom in'},
                {keys: 'Ctrl+-', desc: 'Zoom out'},
                {keys: 'Ctrl+0', desc: 'Reset zoom'},
            ],
        },
        {
            group: 'Drift pad',
            binds: [
                {keys: 'Drag', desc: 'Shift group'},
                {keys: 'Double-click', desc: 'Reset plane'},
                {keys: 'Arrows', desc: 'Nudge'},
                {keys: 'Shift+Arrows', desc: 'Nudge ×5'},
            ],
        },
        {
            group: 'Palette',
            binds: [
                {keys: 'Click', desc: 'Inspect'},
                {keys: 'Ctrl+Click', desc: 'Copy hex'},
                {keys: 'Right-click', desc: 'Lock / copy'},
            ],
        },
    ];
</script>

<Modal {open} {onclose} bare panelClass="w-[420px]" label="Keyboard shortcuts">
    <DialogHeader title="Keyboard shortcuts" {onclose} />
    <div class="max-h-[60vh] overflow-y-auto px-5 pb-5 pt-2">
        {#each keybindings as section}
            <h4
                class="text-fg-dimmed pb-1.5 pt-3.5 text-[10px] font-semibold uppercase tracking-[0.14em]"
            >
                {section.group}
            </h4>
            {#each section.binds as bind}
                <div class="flex h-7 items-center justify-between gap-3">
                    <span class="text-fg-secondary text-[12px]"
                        >{bind.desc}</span
                    >
                    <div class="flex shrink-0 gap-1">
                        {#each bind.keys.split(/\+(?=.)/) as part}
                            <Kbd class="min-w-[22px] justify-center">{part}</Kbd
                            >
                        {/each}
                    </div>
                </div>
            {/each}
        {/each}
    </div>
</Modal>
