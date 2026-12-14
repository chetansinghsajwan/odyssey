import { SvelteSet } from "svelte/reactivity";
import { emptyFilter, type TaskFilter } from "../tasks/filters";
import type { Zoom } from "./scale";

/**
 * What the Gantt chart is showing: its zoom, its filters, and which tasks have their sub-tasks
 * hidden. It lives outside the page so it survives a switch to another view and back.
 */
class GanttState {
    /** How much of the timeline one screen shows. */
    zoom = $state<Zoom>("day");

    /** The filters. The chart uses the assignee, status and tag parts. */
    filter = $state<TaskFilter>(emptyFilter());

    /** The IDs of the tasks whose sub-tasks are hidden. */
    readonly collapsedTaskIds = new SvelteSet<string>();

    /** Hides the sub-tasks of a task, or shows them again. */
    toggleTask(taskId: string): void {
        if (this.collapsedTaskIds.has(taskId)) {
            this.collapsedTaskIds.delete(taskId);
        } else {
            this.collapsedTaskIds.add(taskId);
        }
    }
}

/** The app's one Gantt state. */
export const ganttState = new GanttState();
