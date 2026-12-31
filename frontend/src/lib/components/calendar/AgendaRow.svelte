<script lang="ts">
    import Repeat from "@lucide/svelte/icons/repeat";
    import { useActions } from "#lib/calendar/actions.ts";
    import { describeItem, formatSpanDay, formatTaskTime } from "#lib/calendar/format.ts";
    import type { CalendarItem } from "#lib/calendar/items.ts";
    import type { IsoDate } from "@odyssey/mochi/dates.ts";
    import { session } from "#lib/session/current.ts";
    import { assigneeOf } from "#lib/tasks/people.ts";
    import { toneColor } from "#lib/tasks/status.ts";
    import Avatar from "../tasks/Avatar.svelte";

    let { item, date }: { item: CalendarItem; date: IsoDate } = $props();

    const actions = useActions();

    const label = $derived(describeItem(item, date));
    const assignee = $derived(item.kind === "task" ? assigneeOf(item.task, session.user) : null);

    /** The text in the time column: the span of a task, or what the day of a long task is. */
    const when = $derived.by(() => {
        if (item.kind !== "task") {
            return item.kind === "due" ? "Due" : "";
        }

        return formatTaskTime(item) || formatSpanDay(item, date) || "All day";
    });

    /** Opens what the row shows in its panel or dialog. */
    function open() {
        if (item.kind === "task") {
            actions.openTask(item.task.id);
        } else if (item.kind === "due") {
            actions.openDue(item.id);
        } else {
            actions.openTransaction(item.id);
        }
    }
</script>

<button class="row" type="button" aria-label={label} onclick={open}>
    <span class="when">{when}</span>

    {#if item.kind === "task"}
        <span class="dot" style:background={toneColor(item.tone)}></span>
    {:else if item.kind === "due"}
        <Repeat size={12} aria-hidden="true" />
    {:else}
        <span class="dot money" class:income={item.direction === "income"}></span>
    {/if}

    <span class="text">
        <span class="title">{item.title}</span>
        {#if item.kind === "task"}
            <span class="sub">{item.statusName}</span>
        {:else}
            <span class="sub">{item.subtitle}</span>
        {/if}
    </span>

    {#if item.kind === "task"}
        <Avatar {assignee} size={22} />
    {:else}
        <span class="amount {item.direction}">{item.amountText}</span>
    {/if}
</button>

<style>
    .row {
        display: grid;
        grid-template-columns: 4.25rem 0.75rem minmax(0, 1fr) auto;
        align-items: center;
        gap: var(--space-2);
        width: 100%;
        min-height: 3rem;
        padding: var(--space-1) var(--space-3);
        border: 0;
        background: transparent;
        color: var(--text);
        text-align: left;
        cursor: pointer;
    }

    /* The row sits flush in a clipped card, so the focus ring goes inside it. */
    .row:focus-visible {
        outline-offset: -2px;
    }

    @media (hover: hover) {
        .row:hover {
            background: color-mix(in srgb, var(--text) 4%, transparent);
        }
    }

    .when {
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-variant-numeric: tabular-nums;
    }

    .dot {
        width: 0.625rem;
        height: 0.625rem;
        border-radius: 999px;
    }

    .dot.money {
        background: var(--text-muted);
    }

    .dot.money.income {
        background: var(--success);
    }

    .text {
        display: flex;
        flex-direction: column;
        min-width: 0;
    }

    .title {
        overflow: hidden;
        font-size: var(--text-md);
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .sub {
        overflow: hidden;
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .amount {
        font-weight: 600;
        font-variant-numeric: tabular-nums;
        white-space: nowrap;
    }

    .amount.income {
        color: var(--success);
    }

    .amount.transfer {
        color: var(--text-muted);
    }

    @media (min-width: 48rem) {
        .row {
            grid-template-columns: 5.5rem 0.75rem minmax(0, 1fr) auto;
            gap: var(--space-3);
        }
    }
</style>
