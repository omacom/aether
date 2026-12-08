<script lang="ts">
    import VariantBar from './VariantBar.svelte';
    import PreviewSection from './PreviewSection.svelte';
    import SemanticColors from './SemanticColors.svelte';
    import AppOverrides from './AppOverrides.svelte';
</script>

<div class="flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto">
    <div class="mx-auto flex w-full max-w-[920px] flex-col gap-4 px-5 py-4">
        <VariantBar />
        <PreviewSection />
        <SemanticColors />
        <AppOverrides />
    </div>
</div>
