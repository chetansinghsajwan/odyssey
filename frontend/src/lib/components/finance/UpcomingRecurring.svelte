<script lang="ts">
    import SkipForward from "@lucide/svelte/icons/skip-forward";
    import Check from "@lucide/svelte/icons/check";
    import { flip } from "svelte/animate";
    import { finance } from "#lib/finance/current.ts";
    import { formatDay } from "@odyssey/mochi/dates.ts";
    import { ruleView } from "#lib/finance/row.ts";
    import { arrive, collapse, ms, quick } from "@odyssey/mochi/motion.ts";
    import Button from "@odyssey/mochi/components/Button.svelte";

    let { today }: { today: string } = $props();

    /** How many upcoming transactions the side column lists. */
    const shownCount = 5;

    let busyId = $state<string | null>(null);
    let message = $state<string | null>(null);

    const rules = $derived(finance.rules.slice(0, shownCount));

    /** Confirms or skips the next occurrence of a rule and shows the server's message on failure. */
    async function settle(ruleId: string, action: "confirm" | "skip") {
        busyId = ruleId;
        message = null;

        const answer =
            action === "confirm"
                ? await finance.confirmRule(ruleId)
                : await finance.skipRule(ruleId);

        if (!answer.ok) {
            message = answer.message;
        }

        busyId = null;
    }
</script>

<section class="upcoming" aria-labelledby="upcoming-title">
    <h3 id="upcoming-title">Coming up</h3>

    <div class="list">
        {#if rules.length === 0}
            <p class="empty">Nothing repeats yet. Choose a repeat when you add a transaction, such as rent or a bill.</p>
        {/if}

        {#each rules as rule (rule.id)}
            {@const view = ruleView(rule, finance.lookup)}
            <div class="rule" in:arrive out:collapse animate:flip={{ duration: ms(quick) }}>
                <span class="text">
                    <span class="line">
                        <span class="who">{view.title}</span>
                        <span class="amount {view.tone}">{view.amount}</span>
                    </span>
                    <span class="sub">
                        <span class:overdue={rule.nextDueOn < today}>
                            {rule.nextDueOn < today ? "Was due" : "Due"}
                            {formatDay(rule.nextDueOn)}</span
                        >
                        · {view.subtitle}
                    </span>
                </span>
                <Button
                    round
                    icon={SkipForward}
                    label="Skip {view.title}"
                    disabled={busyId === rule.id}
                    onclick={() => settle(rule.id, "skip")}
                />
                <Button
                    round
                    icon={Check}
                    label="Confirm {view.title}"
                    kind="primary"
                    disabled={busyId === rule.id}
                    onclick={() => settle(rule.id, "confirm")}
                />
            </div>
        {/each}
    </div>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}
</section>

<style>
    .upcoming {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    h3 {
        margin: 0;
        padding: 0 var(--space-1);
        font-size: var(--text-md);
    }

    /* One white card, its rows divided by lines. */
    .list {
        overflow: hidden;
        border-radius: 18px;
        background: var(--surface);
    }

    .empty {
        margin: 0;
        padding: var(--space-4);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .rule {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        min-height: 4rem;
        padding: var(--space-2) var(--space-3) var(--space-2) var(--space-4);
    }

    .rule + .rule {
        border-top: 1px solid var(--border);
    }

    .rule :global(.icon-button.round) {
        width: 2.75rem;
        height: 2.75rem;
    }

    .text {
        display: flex;
        flex: 1;
        flex-direction: column;
        min-width: 0;
    }

    .line {
        display: flex;
        gap: var(--space-1);
        font-weight: 600;
    }

    .who {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .amount {
        font-variant-numeric: tabular-nums;
        white-space: nowrap;
    }

    .amount.income {
        color: var(--success);
    }

    .amount.transfer {
        color: var(--text-muted);
    }

    .sub {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .overdue {
        color: var(--danger);
    }

    .form-error {
        margin: 0;
        font-size: var(--text-sm);
    }
</style>
