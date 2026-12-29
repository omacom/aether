// Shared theme.toml types. They mirror internal/theme/source.go and
// internal/omarchy/themefile.go. Go can send null for a list or map, and the
// code that receives a binding result replaces it with an empty one.
import type {Settings} from './theme';

export type ThemeMode = 'light' | 'dark';
export type LookScope = 'both' | ThemeMode;

export type LookKey =
    | 'hyprland.gaps_in'
    | 'hyprland.gaps_out'
    | 'hyprland.border_size'
    | 'hyprland.active_border'
    | 'hyprland.inactive_border'
    | 'hyprland.rounding'
    | 'hyprland.blur.enabled'
    | 'hyprland.blur.size'
    | 'hyprland.shadow.enabled'
    | 'hyprland.shadow.range'
    | 'terminal.opacity';

// number[] is a four-sided gaps_out; string is a border gradient.
export type LookSettingValue = number | boolean | string | number[];

export interface LookValue {
    value?: LookSettingValue;
    raw?: string; // source text when state is not 'ok'
    state: 'ok' | 'rejected' | 'locked';
}

// An absent key is "not set".
export type LookValues = Partial<Record<LookKey, LookValue>>;

export interface LookSettings {
    both: LookValues;
    light: LookValues;
    dark: LookValues;
}

// The colors of one mode as the editor held them.
export interface SourcePalette {
    colors: string[];
    extended: Record<string, string>;
    native: Record<string, string>;
}

export interface ThemeSource {
    // The theme's folder name. A blueprint finds the theme's files by it.
    name?: string;
    toml: string;
    dirs: string[];
    trusted: boolean;
    files: string[];
    leftOut: string[];
    linksLeftOut: string[]; // links out of a theme that is the user's own
    neovimChanged: boolean;
    // What the editor held when `toml` was read or written. A save writes only
    // what differs from it, so requests send it back unchanged.
    baseline?: Partial<Record<ThemeMode, SourcePalette>>;
}

// The palette of the mode that is not on screen.
export interface ModeState {
    lightMode: boolean;
    palette: string[];
    basePalette: string[];
    extendedColors: Record<string, string>;
    nativeColors: Record<string, string>;
    wallpaperPath: string;
    wallpaperBlur: boolean;
    additionalImages: string[];
    adjustments?: Record<string, number>;
    lockedColors?: number[];
    edited: boolean;
}

export interface DocumentWallpaper {
    path: string;
    shared: boolean;
}

export interface ModePalette {
    palette: string[];
    extendedColors: Record<string, string>;
    nativeColors: Record<string, string>;
    wallpapers: DocumentWallpaper[]; // the first is the main one
}

// Result of LoadThemeForEditing(name). A damaged theme rejects with a
// ThemeFileError instead.
export interface ThemeDocument {
    source?: ThemeSource;
    modes: ThemeMode[];
    shownMode: ThemeMode;
    palettes: Partial<Record<ThemeMode, ModePalette>>;
    look: LookSettings;
    terminalBlur: Partial<Record<ThemeMode, boolean>>;
    keptSections: string[];
    missing: string[];
    linksLeftOut?: string[];
    hasFrame: boolean;
}

export interface OutputPlan {
    format: 'colors.toml' | 'theme.toml';
    reason: '' | 'app-picks' | 'neovim' | 'unsupported' | 'check-failed';
    ignoredPicks: string[]; // app ids
    lookOnly: boolean;
    lookLeftOut: LookKey[];
    leftOut: string[];
    linksLeftOut?: string[];
    // The mode of a second palette that the output cannot hold.
    droppedPalette?: '' | ThemeMode;
    missing: string[];
    // Additional images that are no picture or video.
    unusable?: string[];
    needsNewer: boolean;
    updatesFolder: 'new' | 'same-source' | 'replaces-settings' | 'unmanaged';
}

// The `cause` of the Error that a failed binding call rejects with.
export interface ThemeFileError {
    code:
        | 'unsafe-edit'
        | 'refused-new'
        | 'unmanaged'
        | 'damaged'
        | 'activation'
        | 'recovery-full';
    section?: string;
    key?: string;
    line?: number;
    // The folder of `recovery-full`.
    path?: string;
    // True when live apply was on and the refusal turned it off.
    liveOff?: boolean;
}

// Optional fields of the apply, save, export, sync and blueprint requests. An
// absent look or otherMode keeps what the source has; a look that is present is
// the whole wanted set.
export interface ThemeFileFields {
    source?: ThemeSource;
    otherMode?: ModeState;
    look?: LookSettings;
}

// Request of AddPalette, which returns the ModeState of the added mode.
export interface AddPaletteRequest extends ThemeFileFields {
    palette: string[];
    wallpaperPath: string;
    wallpaperBlur: boolean;
    lightMode: boolean;
    additionalImages: string[];
    extendedColors: Record<string, string>;
    nativeColors: Record<string, string>;
    settings: Settings;
    appOverrides: Record<string, Record<string, string>>;
}

// Request of PlanThemeOutput, which returns an OutputPlan.
export interface PlanThemeOutputRequest extends AddPaletteRequest {
    name: string; // target theme folder; 'aether' for a plain apply
    export: boolean;
}

// What Go says about a theme that a blueprint, a remote command or an imported
// file loaded. `source`, `otherMode` and `look` come beside it.
export interface BlueprintNotices {
    missing?: string[]; // pictures and theme files that are gone
    lookLeftOut?: string[]; // bad look values that the load dropped
    sourceDamaged?: boolean; // the stored theme.toml was dropped
    keptSections?: string[];
    terminalBlur?: Partial<Record<ThemeMode, boolean>>;
    hasFrame?: boolean;
    fromThemeToml?: boolean; // only the colors of a theme.toml were imported
}
