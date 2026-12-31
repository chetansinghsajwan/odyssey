<script lang="ts">
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import X from "@lucide/svelte/icons/x";
    import { onMount, tick, untrack } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { type CalendarActions, provideActions } from "#lib/calendar/actions.ts";
    import { CalendarData } from "#lib/calendar/data.svelte.ts";
    import { dueItems, taskItems, transactionItems } from "#lib/calendar/items.ts";
    import { moveTask } from "#lib/calendar/move.ts";
    import { timelineSpan, visibleSpan } from "#lib/calendar/range.ts";
    import { type CalendarRoute, dayRoute, parseRoute, withRoute } from "#lib/calendar/route.ts";
    import type { Move } from "#lib/calendar/reschedule.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import CalendarHeader from "#lib/components/calendar/CalendarHeader.svelte";
    import DueDialog from "#lib/components/calendar/DueDialog.svelte";
    import MonthGrid from "#lib/components/calendar/MonthGrid.svelte";
    import TimeGrid from "#lib/components/calendar/TimeGrid.svelte";
    import Timeline from "#lib/components/calendar/Timeline.svelte";
    import TransactionDialog from "#lib/components/finance/TransactionDialog.svelte";
    import TransactionPanel from "#lib/components/finance/TransactionPanel.svelte";
    import CreateDialog from "#lib/components/tasks/CreateDialog.svelte";
    import TaskDialog from "#lib/components/tasks/TaskDialog.svelte";
    import { finance } from "#lib/finance/current.ts";
    import { type IsoDate, todayDate } from "@odyssey/mochi/dates.ts";
    import { parseTxQuery, type TxOpenState, withTxState } from "#lib/finance/tx-query.ts";
    import type { Transaction } from "#lib/finance/types.ts";
    import { leave, period } from "@odyssey/mochi/motion.ts";
    import { board, session } from "#lib/session/current.ts";
    import { isNewTaskShortcut } from "#lib/tasks/keys.ts";
    import { closePanel, openCreateDialog } from "#lib/tasks/navigate.ts";
    import { parsePanel, withPanel } from "#lib/tasks/route.ts";

    const today = todayDate();

    const data = new CalendarData((from, to) => finance.api.listTransactions(from, to));

    /** What the timeline has loaded: weeks before today, and 14-day windows from it. */
    let earlierWeeks = $state(0);
    let windows = $state(1);

    /** The day the next create dialog starts on, when it was opened from a day. */
    let createDay = $state<IsoDate>();

    /** The recurring rule whose confirm or skip dialog is open. */
    let dueRuleId = $state<string>();

    /** The message about a task move that failed, or null. */
    let moveMessage = $state<string | null>(null);

    /** Counts saved edits of a transaction, so its panel reads the saved version again. */
    let savedEdits = $state(0);

    const route = $derived(parseRoute(page.url.searchParams, today));
    const panel = $derived(parsePanel(page.url.searchParams));
    const txState = $derived.by<TxOpenState>(() => {
        const state = parseTxQuery(page.url.searchParams);

        // The task panel and the create dialog come first, and `new` there is not a transaction.
        if (panel.kind !== "none" || state.mode === "new") {
            return { mode: "none" };
        }

        return state;
    });

    const isTimeline = $derived(route.view === "timeline");

    /** Changes with the view, the scale and the period, so the content fades when any of them does. */
    const viewKey = $derived(
        isTimeline
            ? "timeline"
            : `${route.scale}:${route.scale === "month" ? route.date.slice(0, 7) : route.date}`,
    );
    const span = $derived(
        isTimeline ? timelineSpan(today, earlierWeeks, windows) : visibleSpan(route.scale, route.date),
    );

    // Strings, so a panel opening, which changes the route object, does not read the range again.
    const spanFrom = $derived(span.from);
    const spanTo = $derived(span.to);
    const wantsTransactions = $derived(route.layers.transactions);

    const items = $derived([
        ...(route.layers.tasks ? taskItems(board.tasks, board.statuses) : []),
        ...(wantsTransactions && finance.state === "ready"
            ? [
                  ...transactionItems(data.transactions, finance.lookup),
                  ...dueItems(finance.rules, finance.lookup, span),
              ]
            : []),
    ]);

    const dueRule = $derived(dueRuleId ? finance.rulesById.get(dueRuleId) : undefined);
    const isLayersOff = $derived(!route.layers.tasks && !route.layers.transactions);

    // Load the finance data once someone is signed in. Signing out forgets it, in the root layout.
    $effect(() => {
        if (session.status === "signed-in" && untrack(() => finance.state) === "idle") {
            void finance.load();
        }

        if (session.status === "signed-out") {
            data.reset();
        }
    });

    // Read the transactions of the days on screen, now and whenever they change.
    $effect(() => {
        const from = spanFrom;
        const to = spanTo;

        if (finance.state === "ready" && wantsTransactions) {
            untrack(() => void data.load({ from, to }));
        }
    });

    // A create dialog that is closed has nothing left to start on.
    $effect(() => {
        if (panel.kind !== "new") {
            createDay = undefined;
        }
    });

    // The rules may have changed since the finance page last loaded them.
    onMount(() => {
        if (finance.state === "ready") {
            void finance.reloadRules();
        }
    });

    /** Moves the page to another calendar state. These replace the history entry. */
    function go(next: CalendarRoute) {
        const query = withRoute(page.url.searchParams, next, today);

        void goto(`${page.url.pathname}${query}`, { replace: true, reset: false });
    }

    /** Moves the transaction panel or dialog, clearing the task panel, since one shows at a time. */
    function showTransaction(state: TxOpenState, replace = false) {
        const search = withPanel(page.url.searchParams, { kind: "none" });

        void goto(withTxState({ pathname: page.url.pathname, search }, state), {
            replace,
            reset: false,
        });
    }

    /** Opens a task's panel and clears the transaction one. */
    function showTask(taskId: string) {
        const search = withPanel(page.url.searchParams, { kind: "view", taskId });

        void goto(withTxState({ pathname: page.url.pathname, search }, { mode: "none" }), {
            reset: false,
        });
    }

    /** Opens the create dialog, on a day when one is given. */
    function addTask(date?: IsoDate) {
        createDay = date;
        void openCreateDialog();
    }

    /** Moves a task, keeping the chip focused when it was, and shows why a save failed. */
    async function moveTaskOnCalendar(task: Task, move: Move, chipKey: string) {
        const hadFocus =
            document.activeElement instanceof HTMLElement &&
            document.activeElement.dataset.chip === chipKey;
        const pending = moveTask(board, task, move);

        await tick();

        if (hadFocus) {
            document.querySelector<HTMLElement>(`[data-chip="${chipKey}"]`)?.focus();
        }

        moveMessage = await pending;
    }

    const actions: CalendarActions = {
        openTask: showTask,
        openTransaction: (transactionId) => showTransaction({ mode: "view", id: transactionId }),
        openDue: (ruleId) => (dueRuleId = ruleId),
        addTask,
        showDay: (date) => go(dayRoute(route, date)),
        moveTask: moveTaskOnCalendar,
    };

    provideActions(actions);

    /** After a transaction was edited or deleted, read the days again. */
    function reloadTransactions() {
        void data.reload();
    }

    /** Closes the transaction dialog: an edit goes back to its panel. */
    function closeTransactionDialog() {
        showTransaction(txState.mode === "edit" ? { mode: "view", id: txState.id } : { mode: "none" }, true);
    }

    /** After an edit is saved, show the saved transaction and read the days again. */
    function onTransactionSaved(tx: Transaction, notice: string | null) {
        finance.notice = notice;
        savedEdits++;
        showTransaction({ mode: "view", id: tx.id }, true);
        reloadTransactions();
    }

    /** After a delete, close the panel and read the days again. */
    function onTransactionDeleted() {
        showTransaction({ mode: "none" }, true);
        reloadTransactions();
    }

    /** After a due occurrence was confirmed or skipped, close its dialog and read the days again. */
    function onDueSettled() {
        dueRuleId = undefined;
        reloadTransactions();
    }

    /** Handles the page-wide keys: N opens the create dialog, Escape closes the panel. */
    function onkeydown(event: KeyboardEvent) {
        if (board.state !== "ready" || event.defaultPrevented || dueRuleId) {
            return;
        }

        if (event.key === "Escape") {
            if (panel.kind !== "none") {
                event.preventDefault();
                void closePanel();
            } else if (txState.mode === "view") {
                event.preventDefault();
                showTransaction({ mode: "none" }, true);
            }

            return;
        }

        if (panel.kind !== "new" && txState.mode !== "edit" && isNewTaskShortcut(event)) {
            event.preventDefault();
            addTask(route.view === "calendar" && route.scale === "day" ? route.date : undefined);
        }
    }
</script>

<svelte:window {onkeydown} />

<svelte:head>
    <title>Calendar - Odyssey</title>
</svelte:head>

{#if board.state === "loading" || board.state === "idle"}
    <Skeleton label="Loading the tasks" />
{:else if board.state === "failed"}
    <LoadError message={board.message} retry={() => board.load()} />
{:else}
    <CalendarHeader
        {route}
        {today}
        onchange={go}
        onnew={() => addTask(route.view === "calendar" && route.scale === "day" ? route.date : undefined)}
    />

    {#if moveMessage}
        <p class="notice error" role="alert">
            <span>{moveMessage}</span>
            <button class="icon-button" type="button" aria-label="Dismiss" onclick={() => (moveMessage = null)}>
                <X size={14} aria-hidden="true" />
            </button>
        </p>
    {/if}

    {#if finance.notice}
        <p class="notice" role="status">
            <span>{finance.notice}</span>
            <button class="icon-button" type="button" aria-label="Dismiss" onclick={() => (finance.notice = null)}>
                <X size={14} aria-hidden="true" />
            </button>
        </p>
    {/if}

    {#if wantsTransactions}
        {#if finance.state === "failed"}
            <p class="notice error" role="alert">
                <span>{finance.message}</span>
                <button class="quiet small" type="button" onclick={() => finance.load()}>
                    Try again
                </button>
            </p>
        {:else if data.state === "failed"}
            <p class="notice error" role="alert">
                <span>Transactions did not load: {data.message}</span>
                <button class="quiet small" type="button" onclick={() => data.reload()}>
                    Try again
                </button>
            </p>
        {:else if finance.state !== "ready" || data.state === "idle"}
            <Skeleton rows={2} label="Loading transactions" />
        {/if}
    {/if}

    {#if isLayersOff}
        <p class="muted">Both layers are off. Turn on Tasks or Transactions to see them here.</p>
    {/if}

    <div class="work">
        <div class="view stage">
            {#key viewKey}
                <div class="page" in:period out:leave>
                    {#if isTimeline}
                        <Timeline
                            {items}
                            {span}
                            {today}
                            showTransactions={route.layers.transactions}
                            showTasks={route.layers.tasks}
                            onearlier={() => earlierWeeks++}
                            onmore={() => windows++}
                        />
                    {:else if route.scale === "month"}
                        <MonthGrid date={route.date} {items} {today} />
                    {:else}
                        <TimeGrid scale={route.scale} date={route.date} {items} {today} />
                    {/if}
                </div>
            {/key}
        </div>

        <TaskDialog />

        {#if txState.mode === "view" || txState.mode === "edit"}
            {#key savedEdits}
                <TransactionPanel
                    id={txState.id}
                    onedit={() => showTransaction({ mode: "edit", id: txState.id })}
                    onclose={() => {
                        showTransaction({ mode: "none" }, true);
                        reloadTransactions();
                    }}
                />
            {/key}
        {/if}
    </div>

    {#if panel.kind === "new"}
        <CreateDialog startDate={createDay} />
    {/if}

    {#if txState.mode === "edit"}
        {#key txState.id}
            <TransactionDialog
                id={txState.id}
                onclose={closeTransactionDialog}
                ondone={onTransactionSaved}
                ondelete={onTransactionDeleted}
            />
        {/key}
    {/if}

    {#if dueRule}
        <DueDialog rule={dueRule} onclose={() => (dueRuleId = undefined)} ondone={onDueSettled} />
    {/if}
{/if}

<style>
    .work {
        display: flex;
        flex-direction: column;
        align-items: flex-start;
    }

    .view {
        flex: 1;
        width: 100%;
        min-width: 0;
    }

    @media (min-width: 48rem) {
        .work {
            flex-direction: row;
            gap: var(--space-4);
        }

        .view {
            width: auto;
        }
    }

    .muted {
        margin: 0 0 var(--space-3);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .notice {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-3);
        margin: 0 0 var(--space-3);
        padding: var(--space-2) var(--space-3);
        border: 1px solid var(--warning);
        border-radius: var(--radius);
        color: var(--text);
        font-size: var(--text-sm);
    }

    .notice.error {
        border-color: var(--danger);
    }

    .small {
        padding: var(--space-1) var(--space-2);
        font-size: var(--text-sm);
    }
</style>
