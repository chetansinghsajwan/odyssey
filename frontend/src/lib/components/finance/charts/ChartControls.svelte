<script lang="ts">
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { finance } from "#lib/finance/current.ts";
    import type { Charts } from "#lib/finance/charts.svelte.ts";
    import type { RangeKind } from "#lib/finance/range.ts";
    import Segmented from "../../Segmented.svelte";
    import SelectChip from "../SelectChip.svelte";

    let { charts }: { charts: Charts } = $props();

    const kinds: { value: RangeKind; label: string }[] = [
        { value: "month", label: "Month" },
        { value: "six-months", label: "6 months" },
        { value: "year", label: "Year" },
        { value: "custom", label: "Custom" },
    ];

    const isCustom = $derived(charts.choice.kind === "custom");
</script>

<div class="ctl">
    <div class="period">
        <button
            class="icon-button"
            type="button"
            aria-label="Previous period"
            disabled={isCustom}
            onclick={() => charts.step(-1)}
        >
            <ChevronLeft size={16} aria-hidden="true" />
        </button>
        <h2 aria-live="polite">{charts.range.title}</h2>
        <button
            class="icon-button"
            type="button"
            aria-label="Next period"
            disabled={isCustom}
            onclick={() => charts.step(1)}
        >
            <ChevronRight size={16} aria-hidden="true" />
        </button>
    </div>

    <Segmented
        tone="soft"
        label="Range"
        value={charts.choice.kind}
        options={kinds}
        onchange={(kind) => charts.setKind(kind)}
    />

    {#if isCustom}
        <label class="date">
            From
            <input
                type="date"
                value={charts.choice.customFrom}
                max={charts.choice.customTo}
                onchange={(event) =>
                    event.currentTarget.value &&
                    charts.setCustom(event.currentTarget.value, charts.choice.customTo)}
            />
        </label>
        <label class="date">
            To
            <input
                type="date"
                value={charts.choice.customTo}
                min={charts.choice.customFrom}
                onchange={(event) =>
                    event.currentTarget.value &&
                    charts.setCustom(charts.choice.customFrom, event.currentTarget.value)}
            />
        </label>
    {/if}

    <span class="grow"></span>

    <SelectChip
        label="Account"
        value={charts.accountId}
        options={[
            { value: "", label: "All accounts" },
            ...finance.accounts.map((a) => ({ value: a.id, label: a.name })),
        ]}
        onchange={(id) => charts.setAccount(id)}
    />
    <SelectChip
        label="Tag"
        value={charts.tagId}
        options={[
            { value: "", label: "Any" },
            ...finance.tags.map((t) => ({ value: t.id, label: t.name })),
        ]}
        onchange={(id) => charts.setTag(id)}
    />
</div>

<style>
    .ctl {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 0.5rem 0.75rem;
    }

    .period {
        display: flex;
        align-items: center;
        gap: 0.375rem;
    }

    h2 {
        min-width: 8rem;
        margin: 0;
        font-size: var(--text-base);
        text-align: center;
    }

    .grow {
        flex: 1;
    }

    .date {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .date input {
        padding: 0.25rem 0.5rem;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
        color: var(--text);
        font-size: var(--text-sm);
    }
</style>
