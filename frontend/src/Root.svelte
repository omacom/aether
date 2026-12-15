<script lang="ts">
    import {onMount, type Component} from 'svelte';
    import UnsupportedScreen from '$lib/components/screens/UnsupportedScreen.svelte';
    import {UNREADABLE_LINES, supportLines} from '$lib/constants/support';
    import {initI18n} from '$lib/i18n/i18n.svelte';
    import {GetSupportStatus} from '../wailsjs/go/main/App';

    interface Blocked {
        state: string;
        output: string;
        lines: string[];
    }

    // App.svelte loads only on a supported system. A blocked window never
    // loads the stores and the editor code that call Wails methods.
    let AppView = $state<Component | null>(null);
    let blocked = $state<Blocked | null>(null);
    let blockedLines = $derived(
        blocked
            ? supportLines(blocked.state, blocked.output, blocked.lines)
            : null
    );

    onMount(async () => {
        // The first screen shows in the Omarchy language.
        await initI18n();

        let next: Blocked | null = null;
        try {
            const support = await GetSupportStatus();
            if (support.state !== 'supported') {
                next = {
                    state: support.state,
                    output: support.output ?? '',
                    lines: support.lines?.length
                        ? support.lines
                        : [...UNREADABLE_LINES],
                };
            }
        } catch {
            // The window fails closed.
            next = {
                state: 'unreadable',
                output: '',
                lines: [...UNREADABLE_LINES],
            };
        }

        if (next === null) {
            AppView = (await import('./App.svelte')).default;
            return;
        }

        blocked = next;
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
