<script lang="ts">
    import EditorTopBar from '$lib/components/layout/EditorTopBar.svelte';
    import StatusBar from '$lib/components/layout/StatusBar.svelte';
    import LeftPanel from '$lib/components/sidebar/LeftPanel.svelte';
    import ThemeEditor from '$lib/components/editor/ThemeEditor.svelte';
    import ColorPickerDialog from '$lib/components/color-picker/ColorPickerDialog.svelte';
</script>

<div class="flex h-full w-full flex-col">
    <EditorTopBar />
    <div class="flex min-h-0 flex-1">
        <LeftPanel />
        <ThemeEditor />
        <ColorPickerDialog />
    </div>
    <StatusBar />
</div>
