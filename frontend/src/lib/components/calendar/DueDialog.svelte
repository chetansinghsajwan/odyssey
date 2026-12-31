<script lang="ts">
    import SkipForward from "@lucide/svelte/icons/skip-forward";
    import X from "@lucide/svelte/icons/x";
    import Check from "@lucide/svelte/icons/check";
    import Repeat from "@lucide/svelte/icons/repeat";
    import { finance } from "#lib/finance/current.ts";
    import { formatDayWithYear } from "@odyssey/mochi/dates.ts";
    import { ruleView } from "#lib/finance/row.ts";
    import type { RecurringRule } from "#lib/finance/types.ts";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";
    import Modal from "@odyssey/mochi/components/Modal.svelte";

    let {
        rule,
        onclose,
        ondone,
    }: {
        rule: RecurringRule;
        onclose: () => void;

        /** Called after the occurrence was confirmed or skipped. */
        ondone: () => void;
    } = $props();

    let isBusy = $state(false);
    let message = $state<string | null>(null);

    const view = $derived(ruleView(rule, finance.lookup));

    /** Confirms or skips the occurrence, and shows the server's message when it fails. */
    async function settle(action: "confirm" | "skip") {
        isBusy = true;
        message = null;

        const answer =
            action === "confirm"
                ? await finance.confirmRule(rule.id)
                : await finance.skipRule(rule.id);

        isBusy = false;

        if (!answer.ok) {
            message = answer.message;

            return;
        }

        ondone();
    }
</script>

<Modal {onclose} labelledby="due-title" width="min(26rem, calc(100% - 2rem))" dismissOnOutside>
<div class="due">
    <h2 id="due-title">
        <Repeat size={16} aria-hidden="true" />
        {view.title}
    </h2>

    <p class="amount {view.tone}">{view.amount}</p>

    <p class="meta">
        Due {formatDayWithYear(rule.nextDueOn)}, {view.subtitle}.
    </p>

    <p class="meta">
        Confirm turns this one into a transaction. Skip leaves it out and moves on to the next.
    </p>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}

    <div class="actions">
        <a class="link" href="/finance/transactions">Open finance</a>
        <span class="grow"></span>
        <IconButton icon={X} label="Close" onclick={onclose} />
        <IconButton icon={SkipForward} label="Skip this one" disabled={isBusy} onclick={() => settle("skip")} />
        <IconButton icon={Check} label="Confirm" kind="primary" disabled={isBusy} onclick={() => settle("confirm")} />
    </div>
</div>
</Modal>

<style>
    .due {
        padding: var(--space-4);
    }

    h2 {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        margin: 0;
        font-size: var(--text-md);
    }

    .amount {
        margin: var(--space-2) 0;
        font-size: var(--text-xl);
        font-weight: 600;
        font-variant-numeric: tabular-nums;
    }

    .amount.income {
        color: var(--success);
    }

    .amount.transfer {
        color: var(--text-muted);
    }

    .meta {
        margin: 0 0 var(--space-2);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .actions {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        margin-top: var(--space-4);
    }

    .grow {
        flex: 1;
    }

    .link {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
