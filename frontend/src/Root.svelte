<script lang="ts">
    import {onMount, type Component} from 'svelte';
    import UnsupportedScreen from '$lib/components/screens/UnsupportedScreen.svelte';
    import {UNREADABLE_LINES} from '$lib/constants/support';
    import {GetSupportStatus} from '../wailsjs/go/main/App';

    // App.svelte loads only on a supported system. A blocked window never
    // loads the stores and the editor code that call Wails methods.
    let AppView = $state<Component | null>(null);
    let blockedLines = $state<string[] | null>(null);

    onMount(async () => {
        let lines: string[] | null = null;
        try {
            const support = await GetSupportStatus();
            if (support.state !== 'supported') {
                lines = support.lines?.length
                    ? support.lines
                    : [...UNREADABLE_LINES];
            }
        } catch {
            // The window fails closed.
            lines = [...UNREADABLE_LINES];
        }

        if (lines === null) {
            AppView = (await import('./App.svelte')).default;
            return;
        }

        blockedLines = lines;
        try {
            const {WindowShow} = await import('../wailsjs/runtime/runtime');
            WindowShow();
        } catch {}
    });
</script>

{#if blockedLines}
    <UnsupportedScreen lines={blockedLines} />
{:else if AppView}
    <AppView />
{/if}
