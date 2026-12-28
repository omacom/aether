export interface OmarchyCapabilities {
    available: boolean;
    version: string;
    themesDir: string;
    stateDir: string;
    currentTheme: string;
    overrideApps: string[];
    // Omarchy reads theme.toml.
    themeToml?: boolean;
}

const EMPTY_CAPABILITIES: OmarchyCapabilities = {
    available: false,
    version: '',
    themesDir: '',
    stateDir: '',
    currentTheme: '',
    overrideApps: [],
};

let capabilities = $state<OmarchyCapabilities>({...EMPTY_CAPABILITIES});
let initialized = false;
let initialization: Promise<void> | null = null;

export function getOmarchyCapabilities(): OmarchyCapabilities {
    return capabilities;
}

export async function refreshOmarchyCapabilities(): Promise<void> {
    try {
        const {GetOmarchyCapabilities} = await import(
            '../../../bindings/aether/app'
        );
        const result = await GetOmarchyCapabilities();
        capabilities = {...result, overrideApps: result.overrideApps ?? []};
    } catch {
        capabilities = {...EMPTY_CAPABILITIES};
    }
    initialized = true;
}

export function initOmarchyCapabilities(): Promise<void> {
    if (initialized) return Promise.resolve();
    if (!initialization) {
        initialization = refreshOmarchyCapabilities().finally(() => {
            initialization = null;
        });
    }
    return initialization;
}
