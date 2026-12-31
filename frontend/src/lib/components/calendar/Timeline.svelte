<script lang="ts">
    import ChevronDown from "@lucide/svelte/icons/chevron-down";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { useActions } from "#lib/calendar/actions.ts";
    import { agendaDays, unscheduledTasks } from "#lib/calendar/agenda.ts";
    import { formatNet } from "#lib/calendar/format.ts";
    import type { CalendarItem } from "#lib/calendar/items.ts";
    import { type DateSpan, timelineEarlierDays, timelineWindowDays } from "#lib/calendar/range.ts";
    import type { IsoDate } from "@odyssey/mochi/dates.ts";
    import { collapse } from "@odyssey/mochi/motion.ts";
    import { board } from "#lib/session/current.ts";
    import { toneColor } from "#lib/tasks/status.ts";
    import AgendaRow from "./AgendaRow.svelte";

    let {
        items,
        span,
        today,
        showTransactions,
        showTasks,
        onearlier,
        onmore,
    }: {
        items: CalendarItem[];
        span: DateSpan;
        today: IsoDate;

        /** True when the Transactions layer is on, which is when a day shows its total. */
        showTransactions: boolean;

        /** True when the Tasks layer is on, which is when the list of unscheduled tasks shows. */
        showTasks: boolean;
        onearlier: () => void;
        onmore: () => void;
    } = $props();

    const actions = useActions();

    let isUnscheduledOpen = $state(false);

    const days = $derived(agendaDays(items, span, today));
    const hasItems = $derived(days.some((day) => day.items.length > 0));
    const unscheduled = $derived(showTasks ? unscheduledTasks(board.tasks, board.statuses) : []);
</script>

<div class="timeline">
    <button class="more" type="button" onclick={onearlier}>
        Show earlier ({timelineEarlierDays} days)
    </button>

    {#each days as day (day.date)}
        <section class="day" aria-label={day.heading}>
            <header>
                <h2>{day.heading}</h2>
                {#if showTransactions && day.netMinor !== null}
                    <span class="total">Net {formatNet(day.netMinor)}</span>
                {/if}
            </header>

            {#each day.items as item (item.key)}
                <div class="item">
                    <AgendaRow {item} date={day.date} />
                </div>
            {:else}
                <p class="nothing">Nothing planned</p>
            {/each}
        </section>
    {/each}

    {#if !hasItems}
        <p class="empty">
            Nothing is planned in these days. Choose New task to schedule one, or turn on the
            other layer.
        </p>
    {/if}

    <button class="more" type="button" onclick={onmore}>
        Show more ({timelineWindowDays} days)
    </button>

    {#if showTasks}
        <section class="unscheduled" aria-labelledby="unscheduled-title">
            <h2 id="unscheduled-title">
                <button
                    class="toggle"
                    type="button"
                    aria-expanded={isUnscheduledOpen}
                    onclick={() => (isUnscheduledOpen = !isUnscheduledOpen)}
                >
                    {#if isUnscheduledOpen}
                        <ChevronDown size={16} aria-hidden="true" />
                    {:else}
                        <ChevronRight size={16} aria-hidden="true" />
                    {/if}
                    Not scheduled
                    <span class="count">{unscheduled.length}</span>
                </button>
            </h2>

            {#if isUnscheduledOpen}
                <div class="list" transition:collapse>
                    {#each unscheduled as entry (entry.task.id)}
                        <button
                            class="plain"
                            type="button"
                            onclick={() => actions.openTask(entry.task.id)}
                        >
                            <span class="dot" style:background={toneColor(entry.tone)}></span>
                            <span class="name">{entry.task.title}</span>
                            <span class="status">{entry.statusName}</span>
                        </button>
                    {:else}
                        <p class="nothing">Every task has a start date.</p>
                    {/each}
                </div>
            {/if}
        </section>
    {/if}
</div>

<style>
    .timeline {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        max-width: 48rem;
    }

    .more {
        align-self: flex-start;
        padding: var(--space-1) var(--space-3);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: transparent;
        color: var(--text-muted);
        font-size: var(--text-sm);
        cursor: pointer;
    }

    @media (hover: hover) {
        .more:hover {
            color: var(--text);
        }
    }

    .day,
    .unscheduled {
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: var(--space-2) var(--space-3);
        border-bottom: 1px solid var(--border);
        background: color-mix(in srgb, var(--text) 4%, transparent);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    h2 {
        margin: 0;
        color: var(--text);
        font-size: var(--text-sm);
    }

    .total {
        font-variant-numeric: tabular-nums;
    }

    .item + .item {
        border-top: 1px solid var(--border);
    }

    .nothing {
        margin: 0;
        padding: var(--space-3) var(--space-3);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .empty {
        margin: 0;
        color: var(--text-muted);
    }

    .toggle {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        width: 100%;
        padding: var(--space-2) var(--space-3);
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-sm);
        font-weight: 600;
        text-align: left;
        cursor: pointer;
    }

    .toggle:focus-visible {
        outline-offset: -2px;
    }

    .count {
        color: var(--text-muted);
        font-weight: 400;
        font-variant-numeric: tabular-nums;
    }

    .list {
        border-top: 1px solid var(--border);
    }

    .plain {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        width: 100%;
        padding: var(--space-2) var(--space-3);
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-md);
        text-align: left;
        cursor: pointer;
    }

    @media (hover: hover) {
        .plain:hover {
            background: color-mix(in srgb, var(--text) 4%, transparent);
        }
    }

    .plain:focus-visible {
        outline-offset: -2px;
    }

    .dot {
        flex: none;
        width: 0.625rem;
        height: 0.625rem;
        border-radius: 999px;
    }

    .name {
        flex: 1;
        min-width: 0;
        overflow: hidden;
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .status {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
