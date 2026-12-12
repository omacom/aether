<script lang="ts">
    import EditorTopBar from '$lib/components/layout/EditorTopBar.svelte';
    import StatusBar from '$lib/components/layout/StatusBar.svelte';
    import ThemeEditor from '$lib/components/editor/ThemeEditor.svelte';
    import {getOnboardingDismissed} from '$lib/stores/ui.svelte';
</script>

<div class="flex h-full min-w-0 flex-1 flex-col">
    {#if getOnboardingDismissed()}<EditorTopBar />{/if}
    <div class="min-h-0 flex-1 overflow-hidden">
        <ThemeEditor />
    </div>
    {#if getOnboardingDismissed()}<StatusBar />{/if}
</div>
