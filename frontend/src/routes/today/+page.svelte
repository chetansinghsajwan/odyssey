<script lang="ts">
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import { onMount, untrack } from "svelte";
    import { addDays, todayDate } from "@odyssey/mochi/dates.ts";
    import { displayCurrency } from "#lib/finance/currency.svelte.ts";
    import { finance } from "#lib/finance/current.ts";
    import { formatMoney } from "#lib/finance/money.ts";
    import { rowView } from "#lib/finance/row.ts";
    import { sumTransactions } from "#lib/finance/transactions.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { board } from "#lib/session/current.ts";
    import { isDone } from "#lib/tasks/status.ts";
    import { dayOf, groupToday } from "#lib/tasks/today.ts";

    let now = $state(new Date());

    onMount(() => {
        const timer = setInterval(() => (now = new Date()), 60_000);

        return () => clearInterval(timer);
    });

    // The money lane needs the finance data, which the finance pages load on their own.
    $effect(() => {
        if (untrack(() => finance.state) === "idle") {
            void finance.load();
        }
    });

    const today = $derived(todayDate(now));

    /** Overdue tasks are the ones the other views call overdue, and the rest start or end today. */
    const groups = $derived(groupToday(board.tasks, board.statuses, now));
    const overdue = $derived(groups.overdue);
    const planned = $derived(groups.planned);

    type Stop = { kind: "task"; task: Task; late: boolean } | { kind: "now" };

    /** The task lane in order, with the "now" stop placed before the first task that starts later. */
    const stops = $derived.by<Stop[]>(() => {
        const list: Stop[] = [
            ...overdue.map((task): Stop => ({ kind: "task", task, late: true })),
            ...planned.map((task): Stop => ({ kind: "task", task, late: false })),
        ];
        const later = list.findIndex(
            (stop) => stop.kind === "task" && !stop.late && new Date(stop.task.startsAt ?? stop.task.endsAt ?? 0) > now,
        );
        list.splice(later === -1 ? list.length : later, 0, { kind: "now" });

        return list;
    });

    const open = $derived(
        [...overdue, ...planned].filter((task) => !isDone(task, board.statuses)).length,
    );

    const money = $derived(
        finance.monthTransactions.filter((tx) => tx.occurredOn === today).map((tx) => rowView(tx, finance.lookup)),
    );
    const spent = $derived(
        sumTransactions(finance.monthTransactions.filter((tx) => tx.occurredOn === today), displayCurrency.code).expenseMinor,
    );
    const net = $derived(sumTransactions(finance.monthTransactions, displayCurrency.code).netMinor);
    const tomorrow = $derived(board.tasks.filter((task) => dayOf(task.startsAt) === addDays(today, 1)).length);

    const heading = $derived(now.toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long" }));
    const clock = (date: Date) => date.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
</script>

<svelte:head>
    <title>Today</title>
</svelte:head>

<header class="head">
    <div>
        <h1>{heading}</h1>
        <p class="summary">
            <span>{open === 0 ? "Nothing left to do" : `${open} left to do`}</span>
            <span>{spent === 0 ? "Nothing spent yet" : `${formatMoney(spent, { decimals: false })} spent`}</span>
        </p>
    </div>

    <a class="month" href="/finance/transactions">
        <span>This month</span>
        <strong>{formatMoney(net, { sign: "always", decimals: false })}</strong>
    </a>
</header>

{#if board.state === "failed"}
    <LoadError message={board.message} retry={() => board.load()} />
{:else if finance.state === "failed"}
    <LoadError message={finance.message} retry={() => finance.load()} />
{:else if board.state !== "ready" || finance.state === "loading" || finance.state === "idle"}
    <Skeleton label="Loading today" />
{:else}
    <div class="day">
        <span class="line" aria-hidden="true"></span>

        <section class="lane tasks" aria-label="Tasks">
            <h2>Tasks</h2>
            <ol>
                {#each stops as stop, index (stop.kind === "now" ? "now" : stop.task.id)}
                    {#if stop.kind === "now"}
                        <li class="now" style:--i={index}>
                            <span class="rule"></span>
                            <span>Now {clock(now)}</span>
                            <span class="ring"></span>
                        </li>
                    {:else}
                        {@const done = isDone(stop.task, board.statuses)}
                        <li class="item" class:done class:late={stop.late} style:--i={index}>
                            <a href="/tasks/board?task={stop.task.id}">
                                <span class="title">{stop.task.title}</span>
                                <span class="when">
                                    {stop.late ? "Overdue" : stop.task.startsAt ? clock(new Date(stop.task.startsAt)) : "Due today"}
                                </span>
                            </a>
                            <span class="ring"></span>
                        </li>
                    {/if}
                {/each}
            </ol>
            {#if planned.length + overdue.length === 0}
                <p class="empty">Nothing is due today. <a href="/tasks/board">Open the tasks</a> to plan something.</p>
            {/if}
        </section>

        <section class="lane money" aria-label="Money">
            <h2>Money</h2>
            <ol>
                {#each money as row, index (index)}
                    <li class="item {row.tone}" style:--i={index}>
                        <span class="diamond"></span>
                        <a href="/finance/transactions">
                            <span class="title">{row.title}</span>
                            <span class="when">{row.subtitle}</span>
                        </a>
                        <span class="amount">{row.amount}</span>
                    </li>
                {/each}
            </ol>
            {#if money.length === 0}
                <p class="empty">No money moved today. <a href="/finance/transactions">Add a transaction</a> when it does.</p>
            {/if}
        </section>
    </div>

    <p class="ahead">
        {tomorrow === 0 ? "Nothing starts tomorrow." : `${tomorrow} ${tomorrow === 1 ? "task starts" : "tasks start"} tomorrow.`}
        <a href="/calendar">Open the calendar</a>
    </p>
{/if}

<style>
    .head {
        display: flex;
        flex-wrap: wrap;
        align-items: flex-end;
        justify-content: space-between;
        gap: var(--space-4);
        margin-bottom: var(--space-8);
    }

    h1 {
        margin: 0;
        font-size: var(--text-xl);
        letter-spacing: -0.01em;
        line-height: 1.1;
    }

    .summary {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1) var(--space-4);
        margin: var(--space-2) 0 0;
        color: var(--text-muted);
        font-size: var(--text-md);
    }

    .month {
        display: flex;
        flex-direction: column;
        align-items: flex-start;
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-decoration: none;
    }

    .month strong {
        color: var(--text);
        font-family: var(--font-display);
        font-size: var(--text-lg);
    }

    /* On a phone the day is one line down the left, with the tasks and then the money beside it. */
    .day {
        position: relative;
        display: grid;
        grid-template-columns: 1fr;
        gap: var(--space-8);
        max-width: 54rem;
        padding-left: var(--space-6);
    }

    .lane {
        grid-column: 1;
        min-width: 0;
    }

    .tasks {
        grid-row: 1;
    }

    .money {
        grid-row: 2;
    }

    h2 {
        margin: 0 0 var(--space-4);
        color: var(--text-muted);
        font-family: var(--font-body);
        font-size: var(--text-sm);
        font-weight: 400;
    }

    ol {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .line {
        position: absolute;
        top: 0;
        bottom: 0;
        left: 0.4375rem;
        width: 1.5px;
        background: var(--border);
        transform-origin: top;
        animation: draw 700ms var(--ease) both;
    }

    .item {
        position: relative;
    }

    .item a {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        color: var(--text);
        text-decoration: none;
    }

    @media (hover: hover) {
        .item a:hover .title {
            text-decoration: underline;
        }
    }

    .title {
        font-size: var(--text-md);
        font-weight: 600;
    }

    .when {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .ring,
    .diamond {
        position: absolute;
        top: 0.25rem;
        width: 0.875rem;
        height: 0.875rem;
        box-sizing: border-box;
        animation: pop 240ms var(--ease) both;
        animation-delay: calc(var(--i) * 70ms + 150ms);
    }

    /* Centered on the line: its center, less half the marker, less the lane's padding. */
    .ring {
        left: calc(0.75px - var(--space-6));
        border: 2px solid var(--text);
        border-radius: 50%;
        background: var(--bg);
    }

    .done .ring {
        border-color: var(--success);
        background: var(--success);
    }

    .done .title {
        color: var(--text-muted);
        text-decoration: line-through;
    }

    .late .ring {
        border-color: var(--danger);
    }

    .late .when {
        color: var(--danger);
    }

    .diamond {
        left: calc(0.4375rem + 0.75px - 0.25rem - var(--space-6));
        top: 0.4rem;
        width: 0.5rem;
        height: 0.5rem;
        background: var(--text);
        transform: rotate(45deg);
    }

    .income .diamond {
        background: var(--success);
    }

    .money .item {
        display: grid;
        grid-template-columns: minmax(0, 1fr) auto;
        gap: 0 var(--space-4);
    }

    .amount {
        align-self: start;
        font-size: var(--text-md);
        font-variant-numeric: tabular-nums;
        font-weight: 600;
    }

    .income .amount {
        color: var(--success);
    }

    .now {
        position: relative;
        display: flex;
        flex-direction: row-reverse;
        align-items: center;
        gap: var(--space-3);
        padding-right: 0;
        font-size: var(--text-sm);
        font-weight: 600;
    }

    .now .rule {
        flex: 1;
        height: 2px;
        background: var(--now);
    }

    .now .ring {
        top: 50%;
        margin-top: -0.4375rem;
        border-color: var(--now);
        background: var(--now);
    }

    .empty {
        margin: 0;
        color: var(--text-muted);
    }

    .ahead {
        margin: var(--space-8) 0 0;
        color: var(--text-muted);
    }

    @keyframes draw {
        from {
            transform: scaleY(0);
        }
    }

    @keyframes pop {
        from {
            opacity: 0;
            transform: scale(0.4);
        }
    }

    .diamond {
        animation-name: pop-diamond;
    }

    @keyframes pop-diamond {
        from {
            opacity: 0;
            transform: rotate(45deg) scale(0.4);
        }
    }

    /* On a wide screen the day is one line down the middle, with the tasks on its left and the money on its right. */
    @media (min-width: 48rem) {
        h1 {
            font-size: var(--text-2xl);
        }

        .month {
            align-items: flex-end;
        }

        .day {
            grid-template-columns: 1fr 2.5rem 1fr;
            gap: 0;
            padding-left: 0;
        }

        .line {
            left: calc(50% - 0.75px);
        }

        .lane {
            grid-row: 1;
        }

        .tasks {
            text-align: right;
        }

        .money {
            grid-column: 3;
        }

        .ring {
            right: calc(-1.25rem - 0.4375rem);
            left: auto;
        }

        /* Beside the line, not on it, so it never sits on a task's ring at the same height. */
        .diamond {
            left: -0.5rem;
        }

        .money .item {
            padding-left: var(--space-3);
        }

        .now {
            flex-direction: row;
        }
    }
</style>
