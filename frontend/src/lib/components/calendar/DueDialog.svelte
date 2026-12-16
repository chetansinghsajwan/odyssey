<script lang="ts">
    import SkipForward from "@lucide/svelte/icons/skip-forward";
    import X from "@lucide/svelte/icons/x";
    import Check from "@lucide/svelte/icons/check";
    import Repeat from "@lucide/svelte/icons/repeat";
    import { onMount } from "svelte";
    import { finance } from "#lib/finance/current.ts";
    import { formatDayWithYear } from "#lib/finance/dates.ts";
    import { ruleView } from "#lib/finance/row.ts";
    import type { RecurringRule } from "#lib/finance/types.ts";
    import { backdrop, dialog as dialogMotion } from "#lib/motion.ts";
    import IconButton from "../IconButton.svelte";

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

    let dialog = $state<HTMLDialogElement>();
    let isBusy = $state(false);
    let message = $state<string | null>(null);

    const view = $derived(ruleView(rule, finance.lookup));

    onMount(() => {
        dialog?.showModal();
    });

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

<div class="scrim" in:backdrop out:backdrop></div>

<!-- Esc is the dialog's own cancel event. A click on the backdrop lands on the dialog itself. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
    bind:this={dialog}
    aria-labelledby="due-title"
    in:dialogMotion
    out:dialogMotion
    oncancel={(event) => {
        event.preventDefault();
        onclose();
    }}
    onclick={(event) => {
        if (event.target === dialog) {
            onclose();
        }
    }}
>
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
        <a class="link" href="/finance">Open finance</a>
        <span class="grow"></span>
        <IconButton icon={X} label="Close" onclick={onclose} />
        <IconButton icon={SkipForward} label="Skip this one" disabled={isBusy} onclick={() => settle("skip")} />
        <IconButton icon={Check} label="Confirm" kind="primary" disabled={isBusy} onclick={() => settle("confirm")} />
    </div>
</dialog>

<style>
    dialog {
        width: min(26rem, calc(100% - 2rem));
        padding: 1.25rem;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
        color: var(--text);
    }

    .scrim {
        position: fixed;
        inset: 0;
        z-index: 30;
        background: color-mix(in srgb, var(--bg) 70%, transparent);
    }

    dialog::backdrop {
        background: transparent;
    }

    h2 {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        margin: 0;
        font-size: var(--text-base);
    }

    .amount {
        margin: 0.5rem 0;
        font-size: var(--text-xl);
        font-weight: 700;
        font-variant-numeric: tabular-nums;
    }

    .amount.income {
        color: var(--green);
    }

    .amount.transfer {
        color: var(--text-muted);
    }

    .meta {
        margin: 0 0 0.5rem;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .actions {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem;
        margin-top: 1rem;
    }

    .grow {
        flex: 1;
    }

    .link {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
