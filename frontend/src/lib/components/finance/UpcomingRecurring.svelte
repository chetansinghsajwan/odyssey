<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import { finance } from "#lib/finance/current.ts";
    import { formatDay } from "#lib/finance/dates.ts";
    import { ruleView } from "#lib/finance/row.ts";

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
        <p class="empty">Nothing repeats yet. Choose a repeat when you add a transaction.</p>
    {/if}

    {#each rules as rule (rule.id)}
        {@const view = ruleView(rule, finance.lookup)}
        <div class="rule">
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
                <button
                    class="button"
                    type="button"
                    disabled={busyId === rule.id}
                    onclick={() => settle(rule.id, "confirm")}
                >
                    <Check size={14} aria-hidden="true" />
                    Confirm
                </button>
                <button
                    class="button button-quiet"
                    type="button"
                    disabled={busyId === rule.id}
                    onclick={() => settle(rule.id, "skip")}
                >
                    Skip
                </button>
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
        gap: 0.625rem;
    }

    h3 {
        margin: 0;
        font-size: 0.8125rem;
    }

    .empty {
        margin: 0;
        color: var(--text-muted);
        font-size: 0.8125rem;
    }

    .rule {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
        padding: 0.625rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        font-size: 0.8125rem;
    }

    .line,
    .sub {
        display: flex;
        justify-content: space-between;
        gap: 0.5rem;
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
        color: var(--green);
    }

    .amount.transfer {
        color: var(--text-muted);
    }

    .sub {
        color: var(--text-muted);
        font-size: 0.75rem;
    }

    .overdue {
        color: var(--red);
    }

    .actions {
        display: flex;
        gap: 0.375rem;
        margin-top: 0.25rem;
    }

    .actions .button {
        padding: 0.25rem 0.625rem;
        font-size: 0.75rem;
    }

    .form-error {
        margin: 0;
        font-size: 0.8125rem;
    }
</style>
