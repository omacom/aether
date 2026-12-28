// The one check before every write of a theme: the backend says what the write
// does, and the user answers what that raises.
import type {Settings} from '$lib/types/theme';
import type {
    OutputPlan,
    PlanThemeOutputRequest,
    ThemeFileFields,
} from '$lib/types/themeToml';
import {planThemeOutput} from '$lib/actions/themeBackend';
import {t} from '$lib/i18n/i18n.svelte';
import {askWriteQuestion, type WriteAsk} from '$lib/stores/writeGate.svelte';
import {
    getDocumentData,
    hasLookValues,
} from '$lib/stores/themeDocumentState.svelte';
import {clearAllSettings} from '$lib/stores/themeDocument.svelte';
import {getThemeSnapshot} from '$lib/stores/theme.svelte';
import {getOmarchyCapabilities} from '$lib/stores/omarchy.svelte';
import {
    showToast,
    setLiveApply,
    getLiveApplySession,
    type ToastAction,
} from '$lib/stores/ui.svelte';

export type WriteRequest = ReturnType<typeof getThemeSnapshot> & {
    settings: Settings;
};

export function filterNativeAppOverrides(
    overrides: Record<string, Record<string, string>>
): Record<string, Record<string, string>> {
    const supported = new Set(getOmarchyCapabilities().overrideApps);
    return Object.fromEntries(
        Object.entries(overrides).filter(([app]) => supported.has(app))
    );
}

// False when the write cannot raise a question, so it costs no backend call.
export function needsOutputPlan(
    request: ThemeFileFields & Partial<WriteRequest>
): boolean {
    if (request.source || hasLookValues(request.look)) return true;
    if (!getOmarchyCapabilities().themeToml) return false;
    return (
        !!request.otherMode ||
        !!request.settings?.selectedNeovimConfig ||
        Object.keys(request.nativeColors ?? {}).length > 0 ||
        Object.values(
            filterNativeAppOverrides(request.appOverrides ?? {})
        ).some(colors => Object.keys(colors).length > 0)
    );
}

export function fetchPlan(
    request: WriteRequest,
    name: string,
    forExport = false
): Promise<OutputPlan> {
    return planThemeOutput({
        ...request,
        appOverrides: filterNativeAppOverrides(request.appOverrides),
        name,
        export: forExport,
    } as PlanThemeOutputRequest);
}

export function showSettingsCleared(undo: ToastAction['run']): void {
    showToast(t('Window settings cleared'), {
        action: {label: t('Undo'), run: undo},
    });
}

// What live apply was told to go on with.
let acceptedLive = '';

// The request without the pictures that are gone, so that the write can go on.
export function withoutFiles(
    request: WriteRequest,
    gone: string[]
): WriteRequest {
    const missing = new Set(gone);
    const strip = <
        T extends {
            wallpaperPath: string;
            wallpaperBlur: boolean;
            additionalImages: string[];
        },
    >(
        palette: T
    ): T => {
        const lost = missing.has(palette.wallpaperPath);
        const images = palette.additionalImages.filter(p => !missing.has(p));
        if (!lost && images.length === palette.additionalImages.length)
            return palette;
        return {
            ...palette,
            wallpaperPath: lost ? '' : palette.wallpaperPath,
            wallpaperBlur: !lost && palette.wallpaperBlur,
            additionalImages: images,
        };
    };
    const stripped = strip(request);
    return request.otherMode
        ? {...stripped, otherMode: strip(request.otherMode)}
        : stripped;
}

export type GateResult =
    | {kind: 'write'; request: WriteRequest; plan?: OutputPlan}
    | {kind: 'cancel' | 'failed'};

export async function passWriteGate(
    request: WriteRequest,
    options: {
        name: string;
        recapture: () => WriteRequest;
        undo: () => void;
        forExport?: boolean;
        live?: boolean;
        isCurrent?: () => boolean;
        // Gone files that the user already agreed to go on without.
        accepted?: string[];
    }
): Promise<GateResult> {
    const live = !!options.live;
    while (needsOutputPlan(request)) {
        let plan: OutputPlan;
        try {
            plan = await fetchPlan(request, options.name, options.forExport);
        } catch (error) {
            console.warn('PlanThemeOutput failed:', error);
            return {kind: 'failed'};
        }
        if (options.isCurrent && !options.isCurrent()) return {kind: 'cancel'};
        const asks: WriteAsk[] = [];
        if (plan.ignoredPicks.length) asks.push('ignored-picks');
        if (plan.lookLeftOut.length) asks.push('settings-left-out');
        if (plan.missing.some(path => !options.accepted?.includes(path)))
            asks.push('missing-files');
        if (!asks.length) return {kind: 'write', request, plan};

        const key = JSON.stringify([
            getLiveApplySession(),
            getDocumentData().id,
            [...plan.ignoredPicks].sort(),
            plan.lookLeftOut,
            plan.missing,
        ]);
        if (live && key === acceptedLive) return {kind: 'write', request, plan};
        const answer = await askWriteQuestion({
            plan,
            asks,
            live,
            canClearSettings: plan.lookOnly,
        });
        if (answer === 'continue') {
            if (live) acceptedLive = key;
            return {kind: 'write', request, plan};
        }
        if (answer === 'cancel') {
            if (live) setLiveApply(false);
            return {kind: 'cancel'};
        }
        if (!clearAllSettings()) return {kind: 'cancel'};
        showSettingsCleared(options.undo);
        // The edit starts a new live apply by itself.
        if (live) return {kind: 'cancel'};
        request = options.recapture();
    }
    return {kind: 'write', request};
}
