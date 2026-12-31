<script lang="ts">
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { finance } from "#lib/finance/current.ts";
    import type { Charts } from "#lib/finance/charts.svelte.ts";
    import type { RangeKind } from "#lib/finance/range.ts";
    import DatePicker from "@odyssey/mochi/components/DatePicker.svelte";
    import Segmented from "@odyssey/mochi/components/Segmented.svelte";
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
        <div class="date">
            From
            <span class="picker">
                <DatePicker
                    label="From"
                    required
                    max={charts.choice.customTo}
                    bind:value={() => charts.choice.customFrom, (from) => from && charts.setCustom(from, charts.choice.customTo)}
                />
            </span>
        </div>
        <div class="date">
            To
            <span class="picker">
                <DatePicker
                    label="To"
                    required
                    min={charts.choice.customFrom}
                    bind:value={() => charts.choice.customTo, (to) => to && charts.setCustom(charts.choice.customFrom, to)}
                />
            </span>
        </div>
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
        gap: var(--space-2) var(--space-3);
    }

    .period {
        display: flex;
        align-items: center;
        gap: var(--space-1);
    }

    h2 {
        min-width: 8rem;
        margin: 0;
        font-size: var(--text-md);
        text-align: center;
    }

    .grow {
        flex: 1;
    }

    .date {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .picker {
        width: 11rem;
    }
</style>
