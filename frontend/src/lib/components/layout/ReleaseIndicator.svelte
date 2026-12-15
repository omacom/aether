<script lang="ts">
    import {onMount} from 'svelte';
    import {showToast} from '$lib/stores/ui.svelte';
    import {t} from '$lib/i18n/i18n.svelte';

    type ReleaseStatus = {
        currentVersion: string;
        latestVersion: string;
        releaseURL: string;
        updateAvailable: boolean;
        updateCommand: string;
    };

    type Status = 'checking' | 'current' | 'available' | 'managed' | 'error';

    let {variant = 'header'}: {variant?: 'header' | 'rail'} = $props();

    let status = $state<Status>('checking');
    let release = $state<ReleaseStatus | null>(null);
    let title = $derived(
        status === 'checking'
            ? t('Checking for Aether updates')
            : status === 'available'
              ? t('Aether {version} is available. Click to upgrade', {
                    version: String(release?.latestVersion),
                })
              : status === 'current'
                ? t('Aether {version} is up to date. Click to check again', {
                      version: String(release?.currentVersion),
                  })
                : t('Could not check for updates. Click to try again')
    );
    let signalClass = $derived(
        status === 'available'
            ? 'bg-warning'
            : status === 'current'
              ? 'bg-success'
              : status === 'error'
                ? 'bg-destructive'
                : 'bg-accent animate-pulse'
    );

    async function refresh(): Promise<void> {
        if (status === 'checking') return;
        status = 'checking';
        try {
            const {GetReleaseStatus} = await import(
                '../../../../wailsjs/go/main/App'
            );
            release = (await GetReleaseStatus(
                __APP_VERSION__
            )) as ReleaseStatus;
            status = release.updateCommand
                ? 'managed'
                : release.updateAvailable
                  ? 'available'
                  : 'current';
        } catch {
            status = 'error';
        }
    }

    async function handleClick(): Promise<void> {
        if (status !== 'available') {
            await refresh();
            return;
        }
        try {
            const {StartUpgrade} = await import(
                '../../../../wailsjs/go/main/App'
            );
            await StartUpgrade();
            showToast(
                t(
                    'Upgrade opened in a terminal. Restart Aether when it completes.'
                ),
                6000
            );
        } catch {
            showToast(
                t('Could not open a terminal. Run: {command}', {
                    command: 'aether upgrade',
                }),
                6000
            );
        }
    }

    onMount(() => {
        status = 'error';
        void refresh();
    });
</script>

<!-- A package manager owns managed installs, so the indicator has nothing to
     offer there. -->
{#if status !== 'managed'}
    <button
        type="button"
        class="text-fg-dimmed hover:bg-bg-hover relative flex items-center justify-center transition-colors {variant ===
        'rail'
            ? 'h-10 w-11'
            : 'h-[30px] w-[30px]'}"
        onclick={handleClick}
        aria-label={title}
        {title}
    >
        {#if status === 'available'}
            <span
                class="bg-warning absolute h-3.5 w-3.5 animate-ping opacity-45"
                style="border-radius: 9999px !important"
                aria-hidden="true"
            ></span>
        {/if}
        <span
            class="{signalClass} relative flex h-2.5 w-2.5 items-center justify-center"
            style="border-radius: 9999px !important"
            aria-hidden="true"
        >
            {#if status === 'available'}
                <svg
                    class="h-2 w-2 text-[#111116]"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="3"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                >
                    <path d="M12 19V5M6 11l6-6 6 6"></path>
                </svg>
            {/if}
        </span>
    </button>
{/if}
