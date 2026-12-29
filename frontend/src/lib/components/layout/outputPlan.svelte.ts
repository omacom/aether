// The plan that a save or export dialog shows before the user confirms.
import {
    captureApplyRequest,
    planCurrentOutput,
} from '$lib/actions/themeActions';
import {needsOutputPlan} from '$lib/actions/writeGate';
import {initOmarchyCapabilities} from '$lib/stores/omarchy.svelte';
import type {OutputPlan} from '$lib/types/themeToml';

type Request = ReturnType<typeof captureApplyRequest>;

export class PlanView {
    plan = $state.raw<OutputPlan | null>(null);
    checking = $state(false);
    failed = $state(false);
    #key = '';
    #id = 0;

    constructor(private forExport = false) {}

    reset(): void {
        this.#id++;
        this.#key = '';
        this.plan = null;
        this.checking = false;
        this.failed = false;
    }

    // Shows a plan that the caller already has for this request.
    adopt(name: string, request: Request, plan: OutputPlan): void {
        this.reset();
        this.#key = JSON.stringify([name, request]);
        this.plan = plan;
    }

    // `seen` is true when what this write raises was on screen before the call,
    // so the write can go on. `always` also asks for a theme whose write raises
    // nothing by itself, to learn about the folder.
    async load(
        name: string,
        request: Request,
        always = false
    ): Promise<{ok: boolean; seen: boolean; plan?: OutputPlan}> {
        const key = JSON.stringify([name, request]);
        if (this.plan && !this.failed && key === this.#key)
            return {ok: true, seen: true, plan: this.plan};
        const id = ++this.#id;
        await initOmarchyCapabilities();
        const needed = needsOutputPlan(request);
        if (id !== this.#id) return {ok: false, seen: false};
        if (!needed && !always) {
            this.reset();
            return {ok: true, seen: true};
        }
        this.checking = true;
        this.failed = false;
        try {
            const plan = await planCurrentOutput(name, this.forExport, request);
            if (id !== this.#id) return {ok: false, seen: false};
            const seen = notices(plan) === notices(this.plan);
            this.plan = plan;
            this.#key = key;
            this.checking = false;
            return {ok: true, seen, plan};
        } catch (error) {
            if (id !== this.#id) return {ok: false, seen: false};
            console.warn('PlanThemeOutput failed:', error);
            this.checking = false;
            // Without a question of its own, the backend check is enough.
            if (!needed) return {ok: true, seen: true};
            this.plan = null;
            this.failed = true;
            return {ok: false, seen: false};
        }
    }
}

// What of a plan the user has to see before the write.
function notices(plan: OutputPlan | null): string {
    return JSON.stringify([
        plan?.ignoredPicks ?? [],
        plan?.lookLeftOut ?? [],
        plan?.leftOut ?? [],
        plan?.linksLeftOut ?? [],
        plan?.droppedPalette ?? '',
        plan?.missing ?? [],
        plan?.unusable ?? [],
    ]);
}
