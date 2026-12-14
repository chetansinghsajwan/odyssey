/**
 * Tracks whether the open edit form holds changes that are not saved. The Tasks layout reads it
 * to ask before a navigation, a close or the Escape key throws those changes away.
 */
class EditGuard {
    /** True while the edit form differs from the saved task. */
    isDirty = $state(false);

    /** The question to ask before discarding changes. */
    readonly question = "Discard the unsaved changes to this task?";

    /** Returns true when it is fine to leave: nothing is unsaved, or the user agreed to discard. */
    confirmLeave(): boolean {
        return !this.isDirty || confirm(this.question);
    }
}

/** The app's one edit guard. */
export const editGuard = new EditGuard();
