<script lang="ts">
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import ListFilter from "@lucide/svelte/icons/list-filter";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Plus from "@lucide/svelte/icons/plus";
    import Trash from "@lucide/svelte/icons/trash";
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import { formatDayHeading, todayDate } from "@odyssey/mochi/dates.ts";
    import { rightClick } from "@odyssey/mochi/context-menu/action.ts";
    import { contextMenu } from "@odyssey/mochi/context-menu/current.ts";
    import type { MenuItem } from "@odyssey/mochi/context-menu/items.ts";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import RunningTimers from "#lib/components/time/RunningTimers.svelte";
    import TimeEntryForm from "#lib/components/time/TimeEntryForm.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import { projectColor, projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { projectPath } from "#lib/projects/tree.ts";
    import { hold } from "#lib/selection/hold.ts";
    import { board } from "#lib/session/current.ts";
    import { groupByDay } from "#lib/time/days.ts";
    import { formatDuration, timerSeconds } from "#lib/time/durations.ts";
    import { time } from "#lib/time/current.ts";
    import type { TimeEntry, TimeEntryInput } from "#lib/time/time.svelte.ts";

    /** The entry being edited, or null. */
    let editing = $state<string | null>(null);

    /** The message about a failed delete, or null. */
    let message = $state<string | null>(null);

    /** The project the list is narrowed to, or an empty text for all. */
    let projectFilter = $state("");

    /** True while the phone shows the project filter under the header. */
    let isFiltering = $state(false);

    /** True while the form for an entry added by hand is open. */
    let isAdding = $state(false);

    /** The current moment, moved on every second while a timer counts, so the clocks tick. */
    let now = $state(Date.now());

    const projectChoices = $derived([
        { value: "", label: "All projects" },
        ...projectOptions(projects.items, { all: true }).slice(1),
    ]);
    const today = $derived(todayDate());

    // Running timers have their own cards, so the days list only the finished entries.
    const finished = $derived(time.items.filter((entry) => !entry.isRunning));
    const shown = $derived(projectFilter === "" ? finished : finished.filter((entry) => entry.projectId === projectFilter));
    const days = $derived(groupByDay(shown));

    /** The time tracked today: the finished entries of today and every running timer. */
    const todaySeconds = $derived(
        (groupByDay(finished).find((day) => day.date === today)?.seconds ?? 0) +
            time.timers.reduce((sum, timer) => sum + timerSeconds(timer, now), 0),
    );

    $effect(() => {
        if (!time.timers.some((timer) => timer.pausedAt === undefined)) {
            return;
        }

        now = Date.now();
        const handle = setInterval(() => (now = Date.now()), 1000);

        return () => clearInterval(handle);
    });

    /** The line under an entry: when it started, its project and its task. */
    function metaOf(entry: TimeEntry): string {
        const project = entry.projectId ? projects.byId.get(entry.projectId) : undefined;
        const task = entry.taskId ? board.taskById(entry.taskId)?.title : undefined;
        const start = new Date(entry.startedAt).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });

        return [start, project ? projectPath(project, projects.byId) : undefined, task].filter(Boolean).join(" · ");
    }

    /** The color of an entry's stripe: its project's, or the border's without one. */
    function stripeOf(entry: TimeEntry): string {
        const project = entry.projectId ? projects.byId.get(entry.projectId) : undefined;

        return project ? projectColor(project.colorIndex) : "var(--border)";
    }

    /** Adds an entry, and closes the form when it worked. It returns the message to show, or null. */
    async function add(input: TimeEntryInput): Promise<string | null> {
        const answer = await time.create(input);

        if (answer.ok) {
            isAdding = false;
        }

        return answer.ok ? null : answer.message;
    }

    /** Saves a change to an entry, and closes the form when it worked. */
    async function change(entry: TimeEntry, input: TimeEntryInput): Promise<string | null> {
        const answer = await time.update(entry.id, input);

        if (answer.ok) {
            editing = null;
        }

        return answer.ok ? null : answer.message;
    }

    /** The menu of an entry, on a right-click or a long press: edit it or delete it. */
    function menuOf(entry: TimeEntry): MenuItem[] {
        return [
            { type: "item", label: "Edit", icon: Pencil, onselect: () => void (editing = entry.id) },
            { type: "separator" },
            { type: "item", label: "Delete", icon: Trash, danger: true, onselect: () => void remove(entry) },
        ];
    }

    /** Opens the menu under a row when a finger holds it, since a phone has no right-click. */
    function holdMenu(node: HTMLElement, items: () => MenuItem[]) {
        let current = items;
        const action = hold(node, () => {
            const box = node.getBoundingClientRect();
            contextMenu.show(box.left + box.width / 2, box.bottom, current());
        });

        return {
            update(next: () => MenuItem[]) {
                current = next;
            },
            destroy: action?.destroy,
        };
    }

    /** Asks before deleting an entry, then deletes it. */
    async function remove(entry: TimeEntry) {
        if (!(await ask("Delete this time entry? This cannot be undone."))) {
            return;
        }

        const answer = await time.delete(entry.id);
        message = answer.ok ? null : answer.message;
    }
</script>

<svelte:head>
    <title>Time - Odyssey</title>
</svelte:head>

<PageHeader title="Time" detail="{formatDuration(todaySeconds)} today" detailBeside>
    {#snippet phoneTools()}
        <Button round icon={ListFilter} label="Filter by project" aria-expanded={isFiltering} onclick={() => (isFiltering = !isFiltering)} />
        <Button round icon={Plus} label="Add an entry by hand" aria-expanded={isAdding} onclick={() => (isAdding = !isAdding)} />
    {/snippet}

    {#snippet actions()}
        <Select bind:value={projectFilter} options={projectChoices} label="Project" variant="compact" />
        <Button kind="quiet" onclick={() => (isAdding = !isAdding)}>
            <Plus size={16} aria-hidden="true" />
            Add an entry by hand
        </Button>
    {/snippet}
</PageHeader>

<!-- A wide screen puts the running timers in a column beside the entries. -->
<div class="page">
    <div class="timers"><RunningTimers {now} /></div>

    <div class="main">
    {#if isFiltering}
        <div class="filter"><Select bind:value={projectFilter} options={projectChoices} label="Project" variant="compact" /></div>
    {/if}

    {#if isAdding}
        <section class="manual" aria-label="Add an entry by hand">
            <TimeEntryForm submitLabel="Add entry" onsave={add} oncancel={() => (isAdding = false)} />
        </section>
    {/if}

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}

    {#if time.state === "failed"}
        <LoadError message={time.message} retry={() => time.retry()} />
    {:else if time.state !== "ready"}
        <Skeleton />
    {:else if time.items.length === 0}
        <p class="muted">No time tracked yet. Start a timer above, or add an entry by hand.</p>
    {/if}

    {#each days as day (day.date)}
        <section class="day" aria-labelledby="day-{day.date}">
            <h2 id="day-{day.date}">
                {day.date === today ? "Today" : formatDayHeading(day.date, today)}
                <span class="total">{formatDuration(day.seconds)}</span>
            </h2>

            <ul class="list">
                {#each day.entries as entry (entry.id)}
                    <li use:rightClick={() => menuOf(entry)} use:holdMenu={() => menuOf(entry)}>
                        {#if editing === entry.id}
                            <TimeEntryForm
                                description={entry.description}
                                taskId={entry.taskId ?? ""}
                                projectId={entry.projectId ?? ""}
                                startedAt={entry.startedAt}
                                durationSeconds={entry.durationSeconds}
                                submitLabel="Save"
                                onsave={(input) => change(entry, input)}
                                oncancel={() => (editing = null)}
                            />
                        {:else}
                            <button class="row" type="button" onclick={() => (editing = entry.id)}>
                                <i class="stripe" style:background={stripeOf(entry)} aria-hidden="true"></i>
                                <span class="text">
                                    <span class="body">{entry.description || "No description"}</span>
                                    <span class="meta">{metaOf(entry)}</span>
                                </span>
                                <span class="length">{formatDuration(entry.durationSeconds ?? 0)}</span>
                            </button>
                        {/if}
                    </li>
                {/each}
            </ul>
        </section>
    {/each}
    </div>
</div>

<style>
    .page,
    .main {
        display: flex;
        flex-direction: column;
        gap: var(--space-6);
    }

    .page {
        max-width: 44rem;
    }

    /* On a phone the filter and the manual form sit above the timers, so the main column dissolves. */
    @media (max-width: 63.99rem) {
        .main {
            display: contents;
        }

        .filter,
        .manual {
            order: -1;
        }
    }

    @media (min-width: 64rem) {
        .page {
            display: grid;
            grid-template-columns: 25rem minmax(0, 1fr);
            align-items: start;
            gap: var(--space-8);
            max-width: 80rem;
        }
    }

    /* A wide screen has the filter in the header row. */
    @media (min-width: 48rem) {
        .filter {
            display: none;
        }
    }

    .manual {
        padding: var(--space-3);
        border-radius: var(--radius-dialog);
        background: var(--surface);
        box-shadow: var(--shadow-card);
    }

    .muted {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .day {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    h2 {
        display: flex;
        align-items: center;
        justify-content: space-between;
        margin: 0;
        padding: 0 var(--space-1);
        font-size: var(--text-md);
    }

    .total {
        padding: 2px 10px;
        border-radius: 999px;
        background: var(--soft);
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 500;
        font-variant-numeric: tabular-nums;
    }

    .list {
        margin: 0;
        padding: 0;
        overflow: hidden;
        border-radius: 18px;
        background: var(--surface);
        list-style: none;
    }

    li + li {
        border-top: 1px solid var(--border);
    }

    /* The form fills the whole row. */
    li :global(.editor) {
        padding: var(--space-3) var(--row-pad);
    }

    .row {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        width: 100%;
        min-height: 4rem;
        padding: var(--space-2) var(--space-4);
        border: 0;
        background: transparent;
        color: var(--text);
        font: inherit;
        text-align: start;
        cursor: pointer;
    }

    .stripe {
        flex: none;
        align-self: stretch;
        width: 4px;
        border-radius: 999px;
    }

    .text {
        display: flex;
        flex: 1;
        flex-direction: column;
        min-width: 0;
    }

    .body,
    .meta {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .meta {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .length {
        flex: none;
        font-weight: 600;
        font-variant-numeric: tabular-nums;
    }
</style>
