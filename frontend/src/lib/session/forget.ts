import { finance } from "../finance/current";
import { ganttState } from "../gantt/state.svelte";
import { habits } from "../habits/current";
import { mood } from "../mood/current";
import { notes } from "../notes/current";
import { avatar } from "../profile/current";
import { projects } from "../projects/current";
import { taskSelection, transactionSelection } from "../selection/current";
import { listState } from "../tasks/list-state.svelte";
import { time } from "../time/current";
import { board } from "./current";

/**
 * Forgets everything the app holds for the signed-out user, so the next person to sign in on the
 * device starts clean. The calendar's transactions and the comments of a task belong to their
 * page and panel, which are gone once the app is on the sign-in page.
 */
export function forgetUser(): void {
    board.reset();
    finance.reset();
    projects.reset();
    notes.reset();
    time.reset();
    habits.reset();
    mood.reset();
    taskSelection.clear();
    transactionSelection.clear();
    ganttState.reset();
    listState.reset();
    avatar.reset();
}
