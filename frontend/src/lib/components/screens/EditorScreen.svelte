<script lang="ts">
    import EditorTopBar from '$lib/components/layout/EditorTopBar.svelte';
    import StatusBar from '$lib/components/layout/StatusBar.svelte';
    import TargetAppsStrip from '$lib/components/layout/TargetAppsStrip.svelte';
    import ThemeEditor from '$lib/components/editor/ThemeEditor.svelte';
    import {getTargetsVisible} from '$lib/stores/ui.svelte';
    import {getOmarchyAvailable} from '$lib/stores/omarchy.svelte';

    let omarchyAvailable = $derived(getOmarchyAvailable());
</script>

<div class="flex h-full min-w-0 flex-1 flex-col">
    <EditorTopBar />
    <div class="min-h-0 flex-1 overflow-hidden">
        <ThemeEditor />
    </div>
    {#if getTargetsVisible() && !omarchyAvailable}
        <TargetAppsStrip />
    {/if}
    <StatusBar />
</div>
