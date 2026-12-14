import type { Task } from "../board/board.svelte";
import type { TaskDraft } from "./draft";
import { formatDayAndTime } from "./format";

/**
 * Returns the end to show read-only in the edit form. The server works the end out, so it can
 * only be shown while the start and the duration are as they were saved. Once the user changes
 * either, the end is unknown until saving and this returns an empty string.
 */
export function editEndText(
    task: Task,
    draft: TaskDraft,
    saved: TaskDraft,
): string {
    if (
        !task.endsAt ||
        draft.startsAt !== saved.startsAt ||
        draft.durationHours !== saved.durationHours
    ) {
        return "";
    }

    return formatDayAndTime(task.endsAt);
}
