import { pad } from "@odyssey/mochi/pad.ts";
import type { Priority, Task, TaskInput } from "../board/board.svelte";
import { fromInputValue, toInputValue } from "../board/dates";

/**
 * The text fields of the task form, as the inputs hold them. Every value is a string or a list
 * so it binds straight to an input. An empty `assigneeId` or `parentId` means none.
 */
export type TaskDraft = {
    title: string;
    description: string;
    statusId: string;
    priority: Priority;
    assigneeId: string;
    parentId: string;

    /** The project, or an empty string for none. */
    projectId: string;
    tagIds: string[];

    /** A `datetime-local` value in the viewer's time zone, or empty. */
    startsAt: string;

    /** The duration in working hours as typed, or empty. */
    durationHours: string;
};

/** The first hour of the working day, used to offer a start time. It is only a suggestion. */
const suggestedStartHour = 9;

/** The first hour after the working day, after which a suggested start moves to tomorrow. */
const suggestedEndHour = 17;

/** Returns the hours of a duration as the form shows them, with no needless decimals. */
function durationText(hours: number | undefined): string {
    return hours === undefined ? "" : String(Math.round(hours * 100) / 100);
}

/** Returns a start time to offer a new task: 09:00 today, or tomorrow once the day is over. */
export function suggestedStart(now: Date): string {
    const start = new Date(now);

    start.setHours(suggestedStartHour, 0, 0, 0);

    if (now.getHours() >= suggestedEndHour) {
        start.setDate(start.getDate() + 1);
    }

    return toInputValue(start.toISOString());
}

/** Returns a start time to offer a task made for a day: 09:00 on that date, as the form shows it. */
export function suggestedStartOn(date: string): string {
    return `${date}T${pad(suggestedStartHour)}:00`;
}

/** Returns the form values of an existing task. */
export function draftFromTask(task: Task): TaskDraft {
    return {
        title: task.title,
        description: task.description,
        statusId: task.statusId,
        priority: task.priority,
        assigneeId: task.assigneeId ?? "",
        parentId: task.parentId ?? "",
        projectId: task.projectId ?? "",
        tagIds: [...task.tagIds],
        startsAt: toInputValue(task.startsAt),
        durationHours: durationText(task.durationHours),
    };
}

/** Returns the form values of a task that is about to be created. */
export function newDraft(defaults: {
    statusId: string;
    assigneeId: string;
    startsAt: string;
    projectId?: string;
}): TaskDraft {
    return {
        title: "",
        description: "",
        statusId: defaults.statusId,
        priority: "none",
        assigneeId: defaults.assigneeId,
        parentId: "",
        projectId: defaults.projectId ?? "",
        tagIds: [],
        startsAt: defaults.startsAt,
        durationHours: defaults.startsAt === "" ? "" : "1",
    };
}

/** Reports whether two drafts hold the same values. */
export function draftsEqual(a: TaskDraft, b: TaskDraft): boolean {
    return JSON.stringify(a) === JSON.stringify(b);
}

/** Returns the message to show when a draft cannot be sent, or null when it can. */
export function validateDraft(draft: TaskDraft): string | null {
    if (draft.title.trim() === "") {
        return "Give the task a title.";
    }

    if (draft.durationHours.trim() !== "") {
        const hours = Number(draft.durationHours);

        if (!Number.isFinite(hours) || hours < 0) {
            return "The duration must be a number of hours, zero or more.";
        }
    }

    return null;
}

/**
 * Turns a draft into the request body. The end is never sent from the form: the server works it
 * out from the start and the duration. The one exception is a task whose end was pinned earlier,
 * which keeps its pin until the user changes the duration, because then the duration follows
 * from the end and sending the end back keeps it where the user left it.
 */
export function draftToInput(draft: TaskDraft, original?: Task): TaskInput {
    const input: TaskInput = {
        parentId: draft.parentId === "" ? undefined : draft.parentId,
        projectId: draft.projectId === "" ? undefined : draft.projectId,
        title: draft.title.trim(),
        description: draft.description,
        assigneeId: draft.assigneeId === "" ? undefined : draft.assigneeId,
        statusId: draft.statusId,
        priority: draft.priority,
        startsAt: fromInputValue(draft.startsAt),
        tagIds: draft.tagIds,
        expectedUpdatedAt: original?.updatedAt,
    };

    const keepsPin =
        original?.isEndPinned === true &&
        draft.durationHours === durationText(original.durationHours);

    if (keepsPin) {
        return { ...input, isEndPinned: true, endsAt: original.endsAt };
    }

    if (draft.durationHours.trim() !== "") {
        return {
            ...input,
            isEndPinned: false,
            durationHours: Number(draft.durationHours),
        };
    }

    // No duration: the end the task already has stays, since the server needs one of the two.
    return { ...input, isEndPinned: false, endsAt: original?.endsAt };
}
