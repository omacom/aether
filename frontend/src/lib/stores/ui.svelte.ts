import {STORAGE_KEYS} from '$lib/constants/storage';

export type Tab =
    | 'editor'
    | 'wallhaven'
    | 'github'
    | 'local'
    | 'favorites'
    | 'blueprints'
    | 'system'
    | 'settings'
    | 'about';

export type Screen = 'editor' | 'wallpapers' | 'library' | 'settings';
export type WallpaperSource =
    | 'all'
    | 'wallhaven'
    | 'github'
    | 'local'
    | 'favorites';
export type LibraryTab = 'blueprints' | 'system' | 'base16';
export type SettingsAnchor = '' | 'about';
// getActiveTab() names the current place with a legacy tab name. It adds the
// 2 places that have no --tab name.
export type ActiveTabName = Tab | 'all' | 'base16';

export const COLOR_MODELS = ['rgb', 'hsl', 'oklch'] as const;
export type ColorModel = (typeof COLOR_MODELS)[number];

export type ToastAction = {label: string; run: () => void};

function isNarrowViewport(): boolean {
    if (
        typeof window === 'undefined' ||
        typeof window.matchMedia !== 'function'
    ) {
        return false;
    }
    return window.matchMedia('(max-width: 639px)').matches;
}

// --- Reactive state ---
let screen = $state<Screen>('editor');
let wallpaperSource = $state<WallpaperSource>('all');
let libraryTab = $state<LibraryTab>('blueprints');
let settingsAnchor = $state<SettingsAnchor>('');
let narrowViewport = $state<boolean>(isNarrowViewport());
let desktopSidebarPref = true;
let sidebarVisible = $state<boolean>(!isNarrowViewport());
let toastMessage = $state<string>('');
let toastVisible = $state<boolean>(false);
let toastAction = $state<ToastAction | null>(null);
let liveApply = $state<boolean>(readBoolPref(STORAGE_KEYS.liveApply, false));
let liveApplySession = $state(0);
let livePending = $state<boolean>(false);
let onboardingDismissed = $state<boolean>(
    readBoolPref(STORAGE_KEYS.onboardingDismissed, false)
);

function readBoolPref(key: string, fallback: boolean): boolean {
    try {
        const v = localStorage.getItem(key);
        if (v === '1') return true;
        if (v === '0') return false;
        return fallback;
    } catch {
        return fallback;
    }
}

function writeBoolPref(key: string, value: boolean): void {
    try {
        localStorage.setItem(key, value ? '1' : '0');
    } catch {}
}
let colorPickerOpen = $state<boolean>(false);
let colorDrag = $state<{color: string; x: number; y: number} | null>(null);
// The inspector target. The inspector is always visible and starts on
// palette index 4.
const DEFAULT_INSPECTOR_INDEX = 4;
let colorPickerIndex = $state<number>(DEFAULT_INSPECTOR_INDEX);
let colorPickerExtKey = $state<string>(''); // non-empty = editing an extended color
let colorPickerOverrideApp = $state<string>(''); // non-empty = editing an app override
let colorPickerOverrideRole = $state<string>(''); // the color role being overridden
let eyedropperActive = $state<boolean>(false);
// The open tab of the Editor `Preview` section. It lives for the session.
export type PreviewTab = 'desktop' | 'terminal' | 'neovim';
let previewTab = $state<PreviewTab>('desktop');
let colorPickerModel = $state<ColorModel>('oklch');
let commandPaletteOpen = $state<boolean>(false);
let keymapOpen = $state<boolean>(false);
let imageEditorOpen = $state<boolean>(false);
let applySaveDialogOpen = $state<boolean>(false);

// --- Getters ---
export function getScreen(): Screen {
    return screen;
}
export function getWallpaperSource(): WallpaperSource {
    return wallpaperSource;
}
export function getPreviewTab(): PreviewTab {
    return previewTab;
}

export function setPreviewTab(tab: PreviewTab): void {
    previewTab = tab;
}

export function getLibraryTab(): LibraryTab {
    return libraryTab;
}
export function getSettingsAnchor(): SettingsAnchor {
    return settingsAnchor;
}
export function getActiveTab(): ActiveTabName {
    if (screen === 'wallpapers') return wallpaperSource;
    if (screen === 'library') return libraryTab;
    if (screen === 'settings')
        return settingsAnchor === 'about' ? 'about' : 'settings';
    return 'editor';
}
export function getSidebarVisible(): boolean {
    return sidebarVisible;
}
export function getIsNarrowViewport(): boolean {
    return narrowViewport;
}
export function getToastMessage(): string {
    return toastMessage;
}
export function getToastVisible(): boolean {
    return toastVisible;
}
export function getColorPickerOpen(): boolean {
    return colorPickerOpen;
}
export function getColorPickerIndex(): number {
    return colorPickerIndex;
}
export function getColorPickerExtKey(): string {
    return colorPickerExtKey;
}
export function getColorPickerOverrideApp(): string {
    return colorPickerOverrideApp;
}
export function getColorPickerOverrideRole(): string {
    return colorPickerOverrideRole;
}
export function getEyedropperActive(): boolean {
    return eyedropperActive;
}
export function getColorPickerModel(): ColorModel {
    return colorPickerModel;
}
export function setColorPickerModel(m: ColorModel): void {
    colorPickerModel = m;
}

// --- Actions ---
// Opening a screen clears the Settings anchor, so a later visit to Settings
// does not scroll to a section.
export function setScreen(next: Screen): void {
    screen = next;
    if (next !== 'settings') settingsAnchor = '';
}
export function setWallpaperSource(source: WallpaperSource): void {
    wallpaperSource = source;
}
export function setLibraryTab(tab: LibraryTab): void {
    libraryTab = tab;
}

// The single entry point for the 9 legacy tab names. It maps each name to a
// screen and a source, a Library tab or a Settings anchor.
export function setActiveTab(tab: Tab): void {
    switch (tab) {
        case 'wallhaven':
        case 'github':
        case 'local':
        case 'favorites':
            wallpaperSource = tab;
            setScreen('wallpapers');
            break;
        case 'blueprints':
        case 'system':
            libraryTab = tab;
            setScreen('library');
            break;
        case 'settings':
            setScreen('settings');
            settingsAnchor = '';
            break;
        case 'about':
            setScreen('settings');
            settingsAnchor = 'about';
            break;
        default:
            setScreen('editor');
    }
}

export function toggleSidebar(): void {
    sidebarVisible = !sidebarVisible;
    if (!narrowViewport) {
        desktopSidebarPref = sidebarVisible;
    }
}

export function setSidebarVisible(visible: boolean): void {
    sidebarVisible = visible;
    if (!narrowViewport) {
        desktopSidebarPref = visible;
    }
}

// Collapse the editor sidebar automatically when entering a narrow (< 640px)
// viewport (e.g. a tiling compositor resizing Wails from desktop to phone width)
// and restore the user's desktop preference on return to wide screens.
export function syncViewportSidebar(narrow: boolean): void {
    if (narrow === narrowViewport) return;
    narrowViewport = narrow;
    if (narrow) {
        desktopSidebarPref = sidebarVisible;
        sidebarVisible = false;
    } else {
        sidebarVisible = desktopSidebarPref;
    }
}

type ToastEntry = {
    message: string;
    action: ToastAction | null;
    duration: number;
};

const toastQueue: ToastEntry[] = [];
let toastTimer: ReturnType<typeof setTimeout> | null = null;

function showCurrentToast(): void {
    const entry = toastQueue[0];
    if (!entry) {
        toastVisible = false;
        toastMessage = '';
        toastAction = null;
        return;
    }
    toastMessage = entry.message;
    toastAction = entry.action;
    toastVisible = true;
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
        toastTimer = null;
        toastQueue.shift();
        showCurrentToast();
    }, entry.duration);
}

export function showToast(
    msg: string,
    durationOrOpts: number | {duration?: number; action?: ToastAction} = 3000
): void {
    const opts =
        typeof durationOrOpts === 'number'
            ? {duration: durationOrOpts}
            : durationOrOpts;
    const entry: ToastEntry = {
        message: msg,
        action: opts.action ?? null,
        duration: opts.duration ?? 3000,
    };
    // Same-message rapid retrigger: reset the timer rather than queueing
    // a duplicate that would just play the same toast twice.
    if (toastQueue[0] && toastQueue[0].message === msg) {
        toastQueue[0] = entry;
        showCurrentToast();
        return;
    }
    toastQueue.push(entry);
    if (toastQueue.length === 1) showCurrentToast();
}

export function dismissCurrentToast(): void {
    if (toastTimer) {
        clearTimeout(toastTimer);
        toastTimer = null;
    }
    toastQueue.shift();
    showCurrentToast();
}

export function getToastAction(): ToastAction | null {
    return toastAction;
}

export function getToastQueueDepth(): number {
    return toastQueue.length;
}

export function getLiveApply(): boolean {
    return liveApply;
}
export function getLiveApplySession(): number {
    return liveApplySession;
}
export function invalidateLiveApplySession(): void {
    liveApplySession++;
}
export function setLiveApply(v: boolean): void {
    if (v !== liveApply) invalidateLiveApplySession();
    liveApply = v;
    writeBoolPref(STORAGE_KEYS.liveApply, v);
    if (!v) livePending = false;
}

export function getLivePending(): boolean {
    return livePending;
}
export function setLivePending(v: boolean): void {
    livePending = v;
}

export function getOnboardingDismissed(): boolean {
    return onboardingDismissed;
}
export function setOnboardingDismissed(v: boolean): void {
    onboardingDismissed = v;
    writeBoolPref(STORAGE_KEYS.onboardingDismissed, v);
}
export function dismissOnboarding(): void {
    setOnboardingDismissed(true);
}
export function reloadOnboardingDismissed(): void {
    onboardingDismissed = readBoolPref(STORAGE_KEYS.onboardingDismissed, false);
}

export function openColorPicker(index: number): void {
    colorPickerIndex = index;
    colorPickerExtKey = '';
    colorPickerOverrideApp = '';
    colorPickerOverrideRole = '';
    colorPickerOpen = true;
}

export function openExtendedColorPicker(key: string): void {
    colorPickerIndex = -1;
    colorPickerExtKey = key;
    colorPickerOverrideApp = '';
    colorPickerOverrideRole = '';
    colorPickerOpen = true;
}

export function openOverrideColorPicker(app: string, role: string): void {
    colorPickerIndex = -1;
    colorPickerExtKey = '';
    colorPickerOverrideApp = app;
    colorPickerOverrideRole = role;
    colorPickerOpen = true;
}

export function closeColorPicker(): void {
    colorPickerOpen = false;
    colorPickerIndex = DEFAULT_INSPECTOR_INDEX;
    colorPickerExtKey = '';
    colorPickerOverrideApp = '';
    colorPickerOverrideRole = '';
    eyedropperActive = false;
}

export function setEyedropperActive(v: boolean): void {
    eyedropperActive = v;
}

export function getCommandPaletteOpen(): boolean {
    return commandPaletteOpen;
}
export function openCommandPalette(): void {
    commandPaletteOpen = true;
}
export function closeCommandPalette(): void {
    commandPaletteOpen = false;
}

export function getKeymapOpen(): boolean {
    return keymapOpen;
}
export function setKeymapOpen(v: boolean): void {
    keymapOpen = v;
}
export function toggleKeymap(): void {
    keymapOpen = !keymapOpen;
}

export function getImageEditorOpen(): boolean {
    return imageEditorOpen;
}
export function setImageEditorOpen(v: boolean): void {
    imageEditorOpen = v;
}

export function getApplySaveDialogOpen(): boolean {
    return applySaveDialogOpen;
}
export function setApplySaveDialogOpen(v: boolean): void {
    applySaveDialogOpen = v;
}

export function getColorDrag(): {color: string; x: number; y: number} | null {
    return colorDrag;
}
export function setColorDrag(
    v: {color: string; x: number; y: number} | null
): void {
    colorDrag = v;
}
