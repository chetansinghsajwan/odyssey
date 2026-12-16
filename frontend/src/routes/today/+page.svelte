<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { addDays, todayDate } from "#lib/finance/dates.ts";
    import { finance } from "#lib/finance/current.ts";
    import { formatInr } from "#lib/finance/money.ts";
    import { rowView } from "#lib/finance/row.ts";
    import { sumTransactions } from "#lib/finance/transactions.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { board } from "#lib/session/current.ts";
    import { isDone } from "#lib/tasks/status.ts";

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
    const dayOf = (timestamp: string | undefined) => (timestamp ? todayDate(new Date(timestamp)) : undefined);

    /** Tasks that ended before today and are still open. */
    const overdue = $derived(
        board.tasks.filter((task) => !isDone(task, board.statuses) && (dayOf(task.endsAt) ?? today) < today),
    );

    /** Tasks that start or end today, earliest first, with the done ones kept so the day shows progress. */
    const planned = $derived(
        board.tasks
            .filter((task) => !overdue.includes(task) && (dayOf(task.startsAt) === today || dayOf(task.endsAt) === today))
            .sort((a, b) => (a.startsAt ?? a.endsAt ?? "").localeCompare(b.startsAt ?? b.endsAt ?? "")),
    );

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
        sumTransactions(finance.monthTransactions.filter((tx) => tx.occurredOn === today)).expenseMinor,
    );
    const net = $derived(sumTransactions(finance.monthTransactions).netMinor);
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
            <span>{spent === 0 ? "Nothing spent yet" : `${formatInr(spent, { decimals: false })} spent`}</span>
        </p>
    </div>

    <a class="month" href="/finance">
        <span>This month</span>
        <strong>{formatInr(net, { sign: "always", decimals: false })}</strong>
    </a>
</header>

{#if board.state !== "ready" || finance.state === "loading" || finance.state === "idle"}
    <p role="status">Loading today…</p>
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
                            <a href="/?task={stop.task.id}">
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
                <p class="empty">Nothing is due today. <a href="/">Open the tasks</a> to plan something.</p>
            {/if}
        </section>

        <section class="lane money" aria-label="Money">
            <h2>Money</h2>
            <ol>
                {#each money as row, index (index)}
                    <li class="item {row.tone}" style:--i={index}>
                        <span class="diamond"></span>
                        <a href="/finance">
                            <span class="title">{row.title}</span>
                            <span class="when">{row.subtitle}</span>
                        </a>
                        <span class="amount">{row.amount}</span>
                    </li>
                {/each}
            </ol>
            {#if money.length === 0}
                <p class="empty">No money moved today. <a href="/finance">Add a transaction</a> when it does.</p>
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
        gap: 1rem;
        margin-bottom: 2.5rem;
    }

    h1 {
        margin: 0;
        font-size: var(--text-2xl);
        letter-spacing: -0.01em;
        line-height: 1.1;
    }

    .summary {
        display: flex;
        flex-wrap: wrap;
        gap: 0.25rem 1.25rem;
        margin: 0.5rem 0 0;
        color: var(--text-muted);
        font-size: var(--text-base);
    }

    .month {
        display: flex;
        flex-direction: column;
        align-items: flex-end;
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-decoration: none;
    }

    .month strong {
        color: var(--text);
        font-family: var(--font-display);
        font-size: var(--text-lg);
    }

    /* The day is one line with the tasks on its left and the money on its right. */
    .day {
        position: relative;
        display: grid;
        grid-template-columns: 1fr 2.5rem 1fr;
        max-width: 54rem;
    }

    .lane {
        grid-row: 1;
        min-width: 0;
    }

    .tasks {
        grid-column: 1;
        text-align: right;
    }

    .money {
        grid-column: 3;
    }

    h2 {
        margin: 0 0 1rem;
        color: var(--text-muted);
        font-family: var(--font-body);
        font-size: var(--text-sm);
        font-weight: 400;
    }

    ol {
        display: flex;
        flex-direction: column;
        gap: 1.25rem;
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .line {
        position: absolute;
        top: 0;
        bottom: 0;
        left: calc(50% - 0.75px);
        width: 1.5px;
        background: var(--border);
        transform-origin: top;
        animation: draw 700ms cubic-bezier(0.33, 1, 0.68, 1) both;
    }

    .item {
        position: relative;
    }

    .item a {
        display: flex;
        flex-direction: column;
        gap: 0.125rem;
        color: var(--text);
        text-decoration: none;
    }

    .item a:hover .title {
        text-decoration: underline;
    }

    .title {
        font-size: var(--text-base);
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
        animation: pop 240ms ease-out both;
        animation-delay: calc(var(--i) * 70ms + 150ms);
    }

    .ring {
        right: calc(-1.25rem - 0.4375rem);
        border: 2px solid var(--text);
        border-radius: 50%;
        background: var(--bg);
    }

    .done .ring {
        border-color: var(--green);
        background: var(--green);
    }

    .done .title {
        color: var(--text-muted);
        text-decoration: line-through;
    }

    .late .ring {
        border-color: var(--red);
    }

    .late .when {
        color: var(--red);
    }

    .diamond {
        left: -0.5rem;
        top: 0.4rem;
        width: 0.5rem;
        height: 0.5rem;
        background: var(--text);
        transform: rotate(45deg);
    }

    .income .diamond {
        background: var(--green);
    }

    .money .item {
        display: grid;
        padding-left: 0.75rem;
        grid-template-columns: minmax(0, 1fr) auto;
        gap: 0 1rem;
    }

    .amount {
        align-self: start;
        font-size: var(--text-base);
        font-variant-numeric: tabular-nums;
        font-weight: 600;
    }

    .income .amount {
        color: var(--green);
    }

    .now {
        position: relative;
        display: flex;
        align-items: center;
        gap: 0.75rem;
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
        margin: 2.5rem 0 0;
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

    @media (max-width: 48rem) {
        h1 {
            font-size: var(--text-xl);
        }

        .month {
            align-items: flex-start;
        }

        .day {
            grid-template-columns: 1fr;
            gap: 2rem;
            padding-left: 1.75rem;
        }

        .line {
            left: 0.4375rem;
        }

        .tasks,
        .money {
            grid-column: 1;
            text-align: left;
        }

        .tasks {
            grid-row: 1;
        }

        .money {
            grid-row: 2;
        }

        .ring {
            right: auto;
            left: calc(-1.75rem);
        }

        .diamond {
            left: -1.5625rem;
        }

        .money .item {
            padding-left: 0;
        }

        .now {
            flex-direction: row-reverse;
        }
    }
</style>
