<script lang="ts">
    import Segmented from './Segmented.svelte';
    import {t} from '$lib/i18n/i18n.svelte';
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
    let sizeOptions: {value: CardSize; label: string; title: string}[] =
        $derived([
            {value: 'small', label: 'S', title: t('Small cards')},
            {value: 'medium', label: 'M', title: t('Medium cards')},
            {value: 'large', label: 'L', title: t('Large cards')},
        ]);
</script>

<Segmented
    options={sizeOptions}
    value={scope === 'library' ? getLibraryCardSize() : getCardSize()}
    onchange={scope === 'library' ? setLibraryCardSize : setCardSize}
    size="sm"
    mono
    label={t('Card size')}
    itemClass="w-[26px] !px-0"
/>
