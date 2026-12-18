import type { Task } from "../board/board.svelte";
import { board, session } from "../session/current";
import { matchesFilter } from "./filters";
import { listState } from "./list-state.svelte";

/** Reports whether the task filter, which the board, the list and the Gantt chart share, lets a task through. */
export function passesFilter(task: Task): boolean {
    return matchesFilter(task, listState.filter, {
        viewerId: session.user?.id,
        tags: board.tags,
    });
}

/** Returns the cards of a board column that pass the filter. */
export function shownCardsIn(statusId: string): Task[] {
    return board.cardsIn(statusId).filter(passesFilter);
}
