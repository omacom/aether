<script lang="ts">
    import {openURL} from '$lib/utils/browser';
    import aetherLogo from '../../../assets/aether-logo.png';
    import {t, N_, splitAt} from '$lib/i18n/i18n.svelte';

    type Link = {label: string; url: string; description: string};

    const links: Link[] = [
        {
            label: 'GitHub',
            url: 'https://github.com/omacom/aether',
            description: N_('Source code and issues'),
        },
        {
            label: N_('Documentation'),
            url: 'https://github.com/omacom/aether/tree/master/docs',
            description: N_('CLI, installation, custom apps, and templates'),
        },
        {
            label: N_('Releases'),
            url: 'https://github.com/omacom/aether/releases/latest',
            description: N_('Latest release notes and downloads'),
        },
        {
            label: 'Omarchy',
            url: 'https://omarchy.org',
            description: N_('The Linux desktop Aether is built for'),
        },
    ];
    const AUTHOR_URL = 'https://x.com/iamdothash';

    // The author link sits inside the sentence.
    let credit = $derived(
        splitAt(
            t('Built by {author} · © {year} · MIT License', {
                year: String(new Date().getFullYear()),
            }),
            '{author}'
        )
    );
</script>

<div class="border-border bg-bg-secondary border p-6">
    <div
        class="mx-auto flex max-w-[440px] flex-col items-center gap-3.5 text-center"
    >
        <img
            src={aetherLogo}
            alt="Aether"
            class="h-[72px] w-[72px] object-contain"
        />
        <div>
            <p class="text-fg-primary text-[24px] font-semibold">Aether</p>
            <p class="text-fg-dimmed mt-1 font-mono text-[12px] font-medium">
                v{__APP_VERSION__}
            </p>
        </div>
        <p class="text-fg-secondary text-pretty text-[13px] leading-[1.55]">
            {t(
                'Aether extracts color palettes from wallpapers and applies cohesive themes across your Linux desktop. Built with Wails, Go, and Svelte 5.'
            )}
        </p>
        <nav
            class="flex flex-wrap justify-center gap-4 text-[12.5px]"
            aria-label={t('Links')}
        >
            {#each links as link}
                <button
                    type="button"
                    class="text-accent hover:text-accent-hover transition-colors"
                    onclick={() => openURL(link.url)}
                    title={t(link.description)}>{t(link.label)}</button
                >
            {/each}
        </nav>
        <p class="text-fg-dimmed mt-3 text-[11px]">
            {credit[0]}<button
                type="button"
                class="text-fg-secondary hover:text-fg-primary underline underline-offset-2 transition-colors"
                onclick={() => openURL(AUTHOR_URL)}
                title={t("Author's X")}>Bjarne Øverli</button
            >{credit[1]}
        </p>
    </div>
</div>
