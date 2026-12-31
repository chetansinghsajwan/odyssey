import type { IsoDate } from "@odyssey/mochi/dates.ts";
import { getContext, setContext } from "svelte";
import type { Task } from "../board/board.svelte";
import type { Move } from "./reschedule";

/** What the pieces of the calendar can ask the page to do. The page provides them once. */
export type CalendarActions = {
    /** Opens the side panel of a task. */
    openTask(taskId: string): void;

    /** Opens the side panel of a transaction. */
    openTransaction(transactionId: string): void;

    /** Opens the confirm or skip dialog of a recurring rule that is due. */
    openDue(ruleId: string): void;

    /** Opens the create dialog with a day filled in as the start. */
    addTask(date: IsoDate): void;

    /** Shows one day in the day view. */
    showDay(date: IsoDate): void;

    /** Moves a task and saves it. `chipKey` is the chip to give focus back to. */
    moveTask(task: Task, move: Move, chipKey: string): Promise<void>;
};

/** The context key. */
const key = Symbol("calendar-actions");

/** Makes the actions available to every calendar component below the caller. */
export function provideActions(actions: CalendarActions): void {
    setContext(key, actions);
}

/** Returns the actions the page provided. */
export function useActions(): CalendarActions {
    const actions = getContext<CalendarActions | undefined>(key);

    if (!actions) {
        throw new Error("the calendar actions are not provided");
    }

    return actions;
}
