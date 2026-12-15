<script lang="ts">
    import Modal from './Modal.svelte';
    import DialogHeader from './DialogHeader.svelte';
    import Kbd from './Kbd.svelte';
    import {t, N_} from '$lib/i18n/i18n.svelte';

    let {open, onclose}: {open: boolean; onclose: () => void} = $props();

    const keybindings = [
        {
            group: N_('General'),
            binds: [
                {keys: 'Ctrl+P', desc: N_('Command palette')},
                {keys: 'Ctrl+K', desc: N_('Show keyboard shortcuts')},
                {keys: 'Ctrl+B', desc: N_('Toggle sidebar')},
                {keys: 'Ctrl+Enter', desc: N_('Apply only')},
                {keys: 'Ctrl+J', desc: N_('Save a new folder and apply')},
                {keys: 'Ctrl+S', desc: N_('Save blueprint')},
                {keys: 'Ctrl+Z', desc: N_('Undo')},
                {keys: 'Ctrl+Shift+Z', desc: N_('Redo')},
                {keys: 'Ctrl++', desc: N_('Zoom in')},
                {keys: 'Ctrl+-', desc: N_('Zoom out')},
                {keys: 'Ctrl+0', desc: N_('Reset zoom')},
                {
                    keys: 'Escape',
                    desc: N_('Close a dialog or cancel the eyedropper'),
                },
            ],
        },
        {
            group: N_('Color Picker'),
            binds: [
                {keys: 'Shift+C', desc: N_('Copy hex value')},
                {keys: 'Shift+V', desc: N_('Paste hex value')},
            ],
        },
        {
            group: N_('Palette'),
            binds: [
                {keys: 'Click', desc: N_('Open color picker')},
                {keys: 'Ctrl+Click', desc: N_('Copy hex value')},
                {keys: 'Shift+Click', desc: N_('Toggle selection')},
                {keys: 'Arrow keys', desc: N_('Move between colors')},
                {keys: 'L', desc: N_('Lock or unlock the focused color')},
                {keys: 'C', desc: N_('Copy the focused color')},
            ],
        },
        {
            group: N_('Image Editor'),
            binds: [
                {keys: 'C', desc: N_('Toggle crop mode')},
                {keys: 'R', desc: N_('Reset all adjustments')},
                {keys: 'B', desc: N_('Toggle before/after')},
                {keys: 'Space', desc: N_('Toggle before/after')},
                {keys: 'Hold \\', desc: N_('Show original while held')},
                {keys: '[', desc: N_('Rotate 90° CCW')},
                {keys: ']', desc: N_('Rotate 90° CW')},
                {keys: 'F', desc: N_('Flip horizontal')},
                {keys: 'V', desc: N_('Flip vertical')},
                {keys: 'Ctrl+Z', desc: N_('Undo filter change')},
                {keys: 'Ctrl+Shift+Z', desc: N_('Redo filter change')},
                {keys: 'Ctrl+Enter', desc: N_('Apply and close')},
                {keys: 'Escape', desc: N_('Exit crop / close')},
            ],
        },
        {
            group: N_('Curves Editor'),
            binds: [
                {keys: 'Click', desc: N_('Add or select point')},
                {keys: 'Ctrl+Click', desc: N_('Remove point')},
                {keys: 'Arrow Keys', desc: N_('Nudge selected point')},
                {keys: 'Shift+Arrow', desc: N_('Nudge by 10×')},
                {keys: 'Delete', desc: N_('Remove selected point')},
            ],
        },
    ];

    // Key names such as Ctrl, Space and Escape stay in English. Only the
    // words that are not key names are translated.
    function keyLabel(part: string): string {
        switch (part) {
            case 'Click':
                return t('Click');
            case 'Arrow keys':
                return t('Arrow keys');
            case 'Arrow Keys':
                return t('Arrow Keys');
            case 'Arrow':
                return t('Arrow');
            case 'Hold \\':
                return t('Hold {key}', {key: '\\'});
        }
        return part;
    }
</script>

<Modal
    {open}
    {onclose}
    bare
    panelClass="w-[420px]"
    label={t('Keyboard shortcuts')}
>
    <DialogHeader title={t('Keyboard shortcuts')} {onclose} />
    <div class="max-h-[60vh] overflow-y-auto px-5 pb-5 pt-2">
        {#each keybindings as section}
            <h4
                class="text-fg-dimmed pb-1.5 pt-3.5 text-[10px] font-semibold uppercase tracking-[0.14em]"
            >
                {t(section.group)}
            </h4>
            {#each section.binds as bind}
                <div class="flex h-7 items-center justify-between gap-3">
                    <span class="text-fg-secondary text-[12px]"
                        >{t(bind.desc)}</span
                    >
                    <!-- A key combination reads left to right in every
                         language. -->
                    <div class="flex shrink-0 gap-1" dir="ltr">
                        <!-- Split on "+" only when a key follows it, so
                             "Ctrl++" shows Ctrl and +. -->
                        {#each bind.keys.split(/\+(?=.)/) as part}
                            <Kbd class="min-w-[22px] justify-center"
                                >{keyLabel(part)}</Kbd
                            >
                        {/each}
                    </div>
                </div>
            {/each}
        {/each}
    </div>
</Modal>
