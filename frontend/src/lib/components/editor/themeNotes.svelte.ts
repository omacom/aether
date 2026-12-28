// The notes about the open theme. The theme bar shows when there is one, so
// both read this one list.
import {
    getThemeNotes,
    themeHasWindowFrame,
} from '$lib/stores/themeDocument.svelte';
import {getNativeAppOverrides} from '$lib/actions/themeActions';
import {getNativeColors} from '$lib/stores/theme.svelte';
import {getSettings} from '$lib/stores/settings.svelte';
import {getOmarchyCapabilities} from '$lib/stores/omarchy.svelte';
import {followCurrentPlan} from '$lib/components/shared/currentPlan.svelte';
import {t} from '$lib/i18n/i18n.svelte';
import {
    appList,
    fileList,
    leftOutList,
    lookNotes,
    sectionList,
} from '$lib/utils/themeText';

export interface ThemeNotesView {
    list: string[];
    // Something that stops an apply or loses a picture or setting.
    warns: boolean;
}

// Call it while a component initializes.
export function followThemeNotes(): () => ThemeNotesView {
    const plan = followCurrentPlan(
        () =>
            !!getOmarchyCapabilities().themeToml &&
            (!!getSettings().selectedNeovimConfig ||
                Object.keys(getNativeColors()).length > 0 ||
                Object.values(getNativeAppOverrides()).some(
                    colors => Object.keys(colors).length > 0
                ))
    );
    let view = $derived.by((): ThemeNotesView => {
        const data = getThemeNotes();
        const list: string[] = [];
        if (data.keptSections.length)
            list.push(
                t(
                    'This theme also styles {list}. Aether keeps that as it is.',
                    {
                        list: sectionList(
                            data.keptSections,
                            themeHasWindowFrame()
                        ),
                    }
                )
            );
        if (data.leftOut.length)
            list.push(
                t(
                    'This theme came from someone else. A copy leaves out: {items}.',
                    {items: leftOutList(data.leftOut)}
                )
            );
        if (data.linksLeftOut.length)
            list.push(
                t('Links that point outside the theme are left out: {items}.', {
                    items: leftOutList(data.linksLeftOut),
                })
            );
        const ignored = plan()?.ignoredPicks ?? [];
        if (ignored.length)
            list.push(
                t('Omarchy will ignore these app colors: {apps}.', {
                    apps: appList(ignored),
                })
            );
        if (data.needsNewer === 'both')
            list.push(
                t(
                    'Your Omarchy uses colors.toml. The other settings in theme.toml need a newer Omarchy.'
                )
            );
        if (data.needsNewer === 'only')
            list.push(
                t(
                    'Applying this theme needs a newer Omarchy. You can still edit it.'
                )
            );
        list.push(...lookNotes(data.lookLeftOut, data.sourceDamaged));
        if (data.missing.length)
            list.push(
                t('These files are gone: {files}.', {
                    files: fileList(data.missing),
                })
            );
        return {
            list,
            warns:
                data.needsNewer === 'only' ||
                !!data.missing.length ||
                !!data.lookLeftOut.length ||
                data.sourceDamaged,
        };
    });
    return () => view;
}
