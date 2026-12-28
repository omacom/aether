import {
    captureApplyRequest,
    planCurrentOutput,
} from '$lib/actions/themeActions';
import type {OutputPlan} from '$lib/types/themeToml';

const DELAY_MS = 400;

// The plan of an apply of what the editor holds, for a note that stays on
// screen. It writes nothing. `wanted` says when there is a reason to ask. Call
// it while a component initializes.
export function followCurrentPlan(
    wanted: () => boolean
): () => OutputPlan | null {
    let plan = $state.raw<OutputPlan | null>(null);
    let key = $derived(wanted() ? JSON.stringify(captureApplyRequest()) : '');
    $effect(() => {
        if (!key) {
            plan = null;
            return;
        }
        let current = true;
        const timer = setTimeout(async () => {
            try {
                const next = await planCurrentOutput();
                if (current) plan = next;
            } catch {
                if (current) plan = null;
            }
        }, DELAY_MS);
        return () => {
            current = false;
            clearTimeout(timer);
        };
    });
    return () => plan;
}
