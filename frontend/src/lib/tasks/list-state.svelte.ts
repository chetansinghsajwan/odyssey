import { SvelteSet } from "svelte/reactivity";
import { emptyFilter, type TaskFilter } from "./filters";
import type { GroupBy, SortBy } from "./grouping";

/**
 * What the task list is showing: its filters, how it is grouped and sorted, and which groups are
 * collapsed. It lives outside the page so it survives a switch to the board or the Gantt chart
 * and back, and so the search box in the shared header can write to it.
 */
class ListState {
    /** The filters, including the search text. */
    filter = $state<TaskFilter>(emptyFilter());

    /** What the list is split into groups by. */
    groupBy = $state<GroupBy>("status");

    /** What the tasks are ordered by. */
    sortBy = $state<SortBy>("start");

    /** True while the filters are unfolded on a phone, where the header's filters button folds them. */
    areFiltersOpen = $state(false);

    /** The keys of the groups that are collapsed. */
    readonly collapsedGroups = new SvelteSet<string>();

    /** Goes back to the starting view, for when the user signs out. */
    reset(): void {
        this.filter = emptyFilter();
        this.groupBy = "status";
        this.sortBy = "start";
        this.areFiltersOpen = false;
        this.collapsedGroups.clear();
    }

    /** Collapses a group, or expands it when it is collapsed. */
    toggleGroup(key: string): void {
        if (this.collapsedGroups.has(key)) {
            this.collapsedGroups.delete(key);
        } else {
            this.collapsedGroups.add(key);
        }
    }
}

/** The app's one list state. */
export const listState = new ListState();
