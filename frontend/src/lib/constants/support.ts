// The text of the blocking message lives in Go (omarchy.SupportMessage). This
// file keeps only the fallback for a failed GetSupportStatus call. It copies
// the lines of the `unreadable` state.
export const UPDATE_COMMAND = 'omarchy-update';

export const UNREADABLE_LINES: readonly string[] = [
    'Aether needs Omarchy 4.5 or later',
    'Aether cannot read the Omarchy version.',
    `To update Omarchy, run ${UPDATE_COMMAND} in a terminal. Then start Aether again.`,
];
