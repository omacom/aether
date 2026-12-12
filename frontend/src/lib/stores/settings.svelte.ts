import type {Settings} from '$lib/types/theme';

const defaults: Settings = {
    wallpaperFolder: '',
    includeZed: false,
    includeVscode: false,
    includeNeovim: false,
    selectedNeovimConfig: '',
    includedApps: {},
};

let settings = $state<Settings>({...defaults});

// Load saved settings on startup
loadSettings();

async function loadSettings() {
    try {
        const {GetSettings} = await import('../../../wailsjs/go/main/App');
        const saved = await GetSettings();
        let cleanedLegacySettings = false;
        if (saved && typeof saved === 'object') {
            const cleaned = {...saved};
            if ('includeGtk' in cleaned) {
                delete cleaned.includeGtk;
                cleanedLegacySettings = true;
            }
            if ('excludedApps' in cleaned) {
                delete cleaned.excludedApps;
                cleanedLegacySettings = true;
            }
            settings = {...defaults, ...cleaned};
            settings = {
                ...settings,
                includedApps: settings.includedApps ?? {},
            };
            if (
                settings.selectedNeovimConfig &&
                !settings.includedApps?.neovim
            ) {
                settings = {
                    ...settings,
                    includeNeovim: true,
                    includedApps: {
                        ...(settings.includedApps ?? {}),
                        neovim: true,
                    },
                };
                cleanedLegacySettings = true;
            }
        }
        if (cleanedLegacySettings) persist();
    } catch {}
}

function persist() {
    import('../../../wailsjs/go/main/App')
        .then(({SaveSettings}) => {
            SaveSettings(settings);
        })
        .catch(() => {});
}

export function getSettings(): Settings {
    return settings;
}

export function updateSettings(partial: Partial<Settings>): void {
    settings = {...settings, ...partial};
    persist();
}

export function setNeovimConfig(config: string): void {
    const includedApps = {...settings.includedApps};
    if (config) includedApps.neovim = true;
    else delete includedApps.neovim;
    updateSettings({
        selectedNeovimConfig: config,
        includeNeovim: !!config,
        includedApps,
    });
}
