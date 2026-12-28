// The question before a write, and the refusal after one. `WriteGateDialogs`
// renders both. The logic is in `actions/writeGate.ts`.
import type {OutputPlan, ThemeFileError} from '$lib/types/themeToml';

export type WriteAsk = 'ignored-picks' | 'settings-left-out' | 'missing-files';
export type WriteAnswer = 'continue' | 'cancel' | 'clear-settings';

export interface WriteQuestion {
    plan: OutputPlan;
    asks: WriteAsk[];
    live: boolean;
    // Clearing the window settings makes the ignored picks work (C30).
    canClearSettings: boolean;
}

let question = $state.raw<WriteQuestion | null>(null);
let resolve: ((answer: WriteAnswer) => void) | null = null;
let writeError = $state.raw<ThemeFileError | null>(null);

export function getWriteQuestion(): WriteQuestion | null {
    return question;
}

export function askWriteQuestion(next: WriteQuestion): Promise<WriteAnswer> {
    answerWriteQuestion('cancel');
    question = next;
    return new Promise(done => (resolve = done));
}

export function answerWriteQuestion(answer: WriteAnswer): void {
    const done = resolve;
    resolve = null;
    question = null;
    done?.(answer);
}

// An unsafe edit: nothing was saved (C9).
export function getWriteError(): ThemeFileError | null {
    return writeError;
}

export function setWriteError(error: ThemeFileError | null): void {
    writeError = error;
}
