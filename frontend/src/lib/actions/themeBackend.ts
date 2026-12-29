// The backend calls of theme.toml, in one place so that tests can mock them.
// Go can send null for a list or map, so every result is normalized here.
import type * as theme from '../../../bindings/aether/internal/theme/models';
import type {
    AddPaletteRequest,
    BlueprintNotices,
    LookSettings,
    ModePalette,
    ModeState,
    OutputPlan,
    PlanThemeOutputRequest,
    SourcePalette,
    ThemeDocument,
    ThemeFileError,
    ThemeFileFields,
    ThemeMode,
    ThemeSource,
} from '$lib/types/themeToml';

const backend = () => import('../../../bindings/aether/app');

// A map of the bindings has no undefined values, whatever its type says.
function strings(
    map: Partial<Record<string, string>> | null | undefined
): Record<string, string> {
    return (map ?? {}) as Record<string, string>;
}

export function normalizeSource(
    source: theme.ThemeSource | null | undefined
): ThemeSource | undefined {
    if (!source) return undefined;
    const {baseline, ...rest} = source;
    const result: ThemeSource = {
        ...rest,
        dirs: source.dirs ?? [],
        files: source.files ?? [],
        leftOut: source.leftOut ?? [],
        linksLeftOut: source.linksLeftOut ?? [],
    };
    // An absent baseline means the colors of `toml`, so none is made up.
    if (baseline) {
        const palettes: Partial<Record<ThemeMode, SourcePalette>> = {};
        for (const [mode, value] of Object.entries(baseline)) {
            if (!value) continue;
            palettes[mode as ThemeMode] = {
                colors: value.colors ?? [],
                extended: strings(value.extended),
                native: strings(value.native),
            };
        }
        result.baseline = palettes;
    }
    return result;
}

// The bindings type the look keys and states as plain strings.
function normalizeLook(look: unknown): LookSettings {
    const given = look as Partial<LookSettings> | null;
    return {
        both: given?.both ?? {},
        light: given?.light ?? {},
        dark: given?.dark ?? {},
    };
}

function normalizeMode(result: theme.ModeState): ModeState {
    return {
        lightMode: result.lightMode,
        palette: result.palette ?? [],
        basePalette: result.basePalette ?? [],
        extendedColors: strings(result.extendedColors),
        nativeColors: strings(result.nativeColors),
        wallpaperPath: result.wallpaperPath,
        wallpaperBlur: result.wallpaperBlur,
        additionalImages: result.additionalImages ?? [],
        lockedColors: result.lockedColors ?? [],
        adjustments: result.adjustments
            ? (result.adjustments as Record<string, number>)
            : undefined,
        edited: result.edited,
    };
}

export async function loadThemeForEditing(
    name: string
): Promise<ThemeDocument> {
    const {LoadThemeForEditing} = await backend();
    const result = await LoadThemeForEditing(name);
    if (!result) throw new Error('LoadThemeForEditing returned nothing');
    const palettes: Partial<Record<ThemeMode, ModePalette>> = {};
    for (const [mode, value] of Object.entries(result.palettes ?? {})) {
        if (!value) continue;
        palettes[mode as ThemeMode] = {
            palette: value.palette ?? [],
            extendedColors: strings(value.extendedColors),
            nativeColors: strings(value.nativeColors),
            wallpapers: value.wallpapers ?? [],
        };
    }
    return {
        source: normalizeSource(result.source),
        modes: (result.modes ?? []) as ThemeMode[],
        shownMode: result.shownMode as ThemeMode,
        palettes,
        look: normalizeLook(result.look),
        terminalBlur: result.terminalBlur ?? {},
        keptSections: result.keptSections ?? [],
        missing: result.missing ?? [],
        linksLeftOut: result.linksLeftOut ?? [],
        hasFrame: !!result.hasFrame,
    };
}

export function normalizePlan(plan: theme.OutputPlan): OutputPlan {
    return {
        ...plan,
        format: plan.format as OutputPlan['format'],
        reason: plan.reason as OutputPlan['reason'],
        updatesFolder: plan.updatesFolder as OutputPlan['updatesFolder'],
        droppedPalette: plan.droppedPalette as OutputPlan['droppedPalette'],
        ignoredPicks: plan.ignoredPicks ?? [],
        lookLeftOut: (plan.lookLeftOut ?? []) as OutputPlan['lookLeftOut'],
        leftOut: plan.leftOut ?? [],
        linksLeftOut: plan.linksLeftOut ?? [],
        missing: plan.missing ?? [],
        unusable: plan.unusable ?? [],
    };
}

export async function planThemeOutput(
    request: PlanThemeOutputRequest
): Promise<OutputPlan> {
    const {PlanThemeOutput} = await backend();
    return normalizePlan(await PlanThemeOutput(request));
}

export async function addPalette(
    request: AddPaletteRequest
): Promise<ModeState> {
    const {AddPalette} = await backend();
    const result = await AddPalette(request);
    if (!result) throw new Error('AddPalette returned nothing');
    return normalizeMode(result);
}

// The theme.toml fields of a binding result, an event or a blueprint, with the
// notices that came with them.
export function readThemeFiles(
    result: object
): ThemeFileFields & BlueprintNotices {
    const {source, otherMode, look, ...rest} = result as {
        source?: theme.ThemeSource | null;
        otherMode?: theme.ModeState | null;
        look?: unknown;
    } & BlueprintNotices;
    return {
        missing: rest.missing,
        lookLeftOut: rest.lookLeftOut,
        sourceDamaged: rest.sourceDamaged,
        keptSections: rest.keptSections,
        terminalBlur: rest.terminalBlur,
        hasFrame: rest.hasFrame,
        fromThemeToml: rest.fromThemeToml,
        source: normalizeSource(source),
        otherMode: otherMode ? normalizeMode(otherMode) : undefined,
        look: look ? normalizeLook(look) : undefined,
    };
}

// The structured refusal of a failed call, or null.
export function readThemeFileError(error: unknown): ThemeFileError | null {
    const cause = (error as {cause?: unknown} | null)?.cause;
    return cause && typeof (cause as ThemeFileError).code === 'string'
        ? (cause as ThemeFileError)
        : null;
}
