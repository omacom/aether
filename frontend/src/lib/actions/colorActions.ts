import {
    getColorPickerIndex,
    getColorPickerExtKey,
    getColorPickerNativeKey,
    getColorPickerOverrideApp,
    getColorPickerOverrideRole,
} from '$lib/stores/ui.svelte';
import {
    getLockedColors,
    setColor,
    setExtendedColor,
    editNativeColor,
    editAppOverride,
} from '$lib/stores/theme.svelte';

// The inspector, clipboard and eyedropper all edit the same target.
export function applyInspectorColor(hex: string): boolean {
    const app = getColorPickerOverrideApp();
    const role = getColorPickerOverrideRole();
    const key = getColorPickerExtKey();
    const native = getColorPickerNativeKey();
    const index = getColorPickerIndex();
    if (app && role) editAppOverride(app, role, hex);
    else if (native) editNativeColor(native, hex);
    else if (key) setExtendedColor(key, hex);
    else if (getLockedColors()[index]) return false;
    else setColor(index, hex);
    return true;
}
