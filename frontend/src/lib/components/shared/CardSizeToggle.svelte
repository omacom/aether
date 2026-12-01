<script lang="ts">
    import Segmented from './Segmented.svelte';
    import {
        getCardSize,
        setCardSize,
        getLibraryCardSize,
        setLibraryCardSize,
        type CardSize,
    } from '$lib/stores/cardsize.svelte';

    // S / M / L segmented control for the grid card size. The Library scope
    // has its own stored value. Every other screen shares the Wallpapers one.
    let {scope = 'wallpapers'}: {scope?: 'wallpapers' | 'library'} = $props();
    const sizeOptions: {value: CardSize; label: string; title: string}[] = [
        {value: 'small', label: 'S', title: 'Small cards'},
        {value: 'medium', label: 'M', title: 'Medium cards'},
        {value: 'large', label: 'L', title: 'Large cards'},
    ];
</script>

<Segmented
    options={sizeOptions}
    value={scope === 'library' ? getLibraryCardSize() : getCardSize()}
    onchange={scope === 'library' ? setLibraryCardSize : setCardSize}
    size="sm"
    mono
    label="Card size"
    itemClass="w-[26px] !px-0"
/>
