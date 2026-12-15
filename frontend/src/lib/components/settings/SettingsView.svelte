<script lang="ts">
    import {getSettings, updateSettings} from '$lib/stores/settings.svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    let choosingFolder = $state(false);
    let wallpaperFolder = $derived(
        getSettings().wallpaperFolder || '~/Wallpapers'
    );

    async function chooseWallpaperFolder() {
        choosingFolder = true;
        try {
            const {ChooseWallpaperFolder} = await import(
                '../../../../wailsjs/go/main/App'
            );
            const folder = await ChooseWallpaperFolder();
            if (!folder) return;

            updateSettings({wallpaperFolder: folder});
            showToast(t('Wallpaper folder updated'));
        } catch (err) {
            console.error('ChooseWallpaperFolder failed', err);
            showToast(t('Failed to set wallpaper folder'));
        } finally {
            choosingFolder = false;
        }
    }
</script>

<div
    class="border-border bg-bg-secondary grid grid-cols-[auto_minmax(0,1fr)] items-start gap-4 border p-[18px] sm:grid-cols-[auto_minmax(0,1fr)_auto]"
>
    <div
        class="bg-accent-muted text-accent flex h-9 w-9 shrink-0 items-center justify-center"
    >
        <svg
            class="h-4 w-4"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
        >
            <path
                d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"
            ></path>
        </svg>
    </div>

    <div class="min-w-0">
        <div class="text-fg-primary text-[13px] font-semibold">
            {t('Wallpaper folder')}
        </div>
        <p class="text-fg-dimmed mb-3 mt-[3px] text-[12px]">
            {t(
                'The Local source scans this folder and all of its subfolders for images.'
            )}
        </p>
        <div
            class="bg-bg-primary border-border text-fg-secondary truncate border px-[11px] py-[9px] font-mono text-[12px] font-medium"
            title={wallpaperFolder}
            dir="ltr"
        >
            {wallpaperFolder}
        </div>
    </div>

    <button
        type="button"
        class="bg-accent text-accent-fg hover:bg-accent-hover col-span-2 h-8 w-full shrink-0 px-3.5 text-[12px] font-semibold transition-colors disabled:cursor-wait disabled:opacity-60 sm:col-span-1 sm:w-auto"
        onclick={chooseWallpaperFolder}
        disabled={choosingFolder}
    >
        {choosingFolder ? t('Choosing…') : t('Choose folder…')}
    </button>
</div>
