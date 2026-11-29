<script lang="ts">
    import type {Seg} from '$lib/constants/preview-samples';
    import type {PreviewRoles} from '$lib/utils/preview-roles';

    let {segs, r}: {segs: Seg[]; r: PreviewRoles} = $props();
</script>

{#each segs as seg, n (n)}<span
        style:color={seg.role ? r[seg.role] : undefined}
        style:font-style={seg.italic ? 'italic' : undefined}
        style:font-weight={seg.bold ? '700' : undefined}>{seg.text}</span
    >{/each}
