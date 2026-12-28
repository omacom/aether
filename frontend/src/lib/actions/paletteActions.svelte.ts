// Add the other light or dark palette to the theme (C22).
import type {AddPaletteRequest} from '$lib/types/themeToml';
import {addPalette} from '$lib/actions/themeBackend';
import {captureApplyRequest, undoAction} from '$lib/actions/themeActions';
import {filterNativeAppOverrides} from '$lib/actions/writeGate';
import {t} from '$lib/i18n/i18n.svelte';
import {showToast} from '$lib/stores/ui.svelte';
import {addParkedPalette, getLightMode} from '$lib/stores/theme.svelte';
import {canAddPalette} from '$lib/stores/themeDocument.svelte';
import {getDocumentData} from '$lib/stores/themeDocumentState.svelte';

let adding = $state(false);

export function getIsAddingPalette(): boolean {
    return adding;
}

// Returns true when the editor shows the new palette.
export async function addOtherPalette(): Promise<boolean> {
    if (adding || !canAddPalette()) return false;
    adding = true;
    const light = !getLightMode();
    const {id} = getDocumentData();
    try {
        const request = captureApplyRequest();
        const converted = await addPalette({
            ...request,
            appOverrides: filterNativeAppOverrides(request.appOverrides),
        } as AddPaletteRequest);
        // Another theme or mode took over while the copy was converted.
        if (
            getDocumentData().id !== id ||
            !canAddPalette() ||
            getLightMode() === light
        )
            return false;
        addParkedPalette(converted);
        showToast(
            light ? t('Added a light palette') : t('Added a dark palette'),
            {action: {label: t('Undo'), run: undoAction}}
        );
        return true;
    } catch (error) {
        console.warn('AddPalette failed:', error);
        showToast(
            light
                ? t('Couldn’t add the light palette')
                : t('Couldn’t add the dark palette')
        );
        return false;
    } finally {
        adding = false;
    }
}
