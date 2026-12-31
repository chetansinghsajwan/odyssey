<script lang="ts">
    import SkipForward from "@lucide/svelte/icons/skip-forward";
    import Check from "@lucide/svelte/icons/check";
    import { flip } from "svelte/animate";
    import { finance } from "#lib/finance/current.ts";
    import { formatDay } from "@odyssey/mochi/dates.ts";
    import { ruleView } from "#lib/finance/row.ts";
    import { arrive, collapse, ms, quick } from "@odyssey/mochi/motion.ts";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";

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

    {#if rules.length === 0}
        <p class="empty">Nothing repeats yet. Choose a repeat when you add a transaction, such as rent or a bill.</p>
    {/if}

    {#each rules as rule (rule.id)}
        {@const view = ruleView(rule, finance.lookup)}
        <div class="rule" in:arrive out:collapse animate:flip={{ duration: ms(quick) }}>
            <div class="line">
                <span class="who">{view.title}</span>
                <span class="amount {view.tone}">{view.amount}</span>
            </div>
            <div class="sub">
                <span class:overdue={rule.nextDueOn < today}>
                    {rule.nextDueOn < today ? "Was due" : "Due"}
                    {formatDay(rule.nextDueOn)}
                </span>
                <span>{view.subtitle}</span>
            </div>
            <div class="actions">
                <IconButton
                    icon={Check}
                    label="Confirm {view.title}"
                    kind="primary"
                    disabled={busyId === rule.id}
                    onclick={() => settle(rule.id, "confirm")}
                />
                <IconButton
                    icon={SkipForward}
                    label="Skip {view.title}"
                    disabled={busyId === rule.id}
                    onclick={() => settle(rule.id, "skip")}
                />
            </div>
        </div>
    {/each}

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
        font-size: var(--text-sm);
    }

    .empty {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .rule {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        padding: var(--space-2);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        font-size: var(--text-sm);
    }

    .line,
    .sub {
        display: flex;
        justify-content: space-between;
        gap: var(--space-2);
    }

    .who {
        overflow: hidden;
        font-weight: 600;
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

    .sub {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .overdue {
        color: var(--danger);
    }

    .actions {
        display: flex;
        gap: var(--space-1);
        margin-top: var(--space-1);
    }

    .form-error {
        margin: 0;
        font-size: var(--text-sm);
    }
</style>
