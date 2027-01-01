<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { finance } from "#lib/finance/current.ts";
    import type { Charts } from "#lib/finance/charts.svelte.ts";
    import type { RangeKind } from "#lib/finance/range.ts";
    import DateRangePicker from "@odyssey/mochi/components/DateRangePicker.svelte";
    import Segmented from "@odyssey/mochi/components/Segmented.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";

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
        <Button icon={ChevronLeft} label="Previous period" small disabled={isCustom} onclick={() => charts.step(-1)} />
        <h2 aria-live="polite">{charts.range.title}</h2>
        <Button icon={ChevronRight} label="Next period" small disabled={isCustom} onclick={() => charts.step(1)} />
    </div>

    <Segmented
        tone="soft"
        label="Range"
        value={charts.choice.kind}
        options={kinds}
        onchange={(kind) => charts.setKind(kind)}
    />

    {#if isCustom}
        <div class="picker">
            <DateRangePicker
                label="Custom range"
                start={charts.choice.customFrom}
                end={charts.choice.customTo}
                onchange={(from, to) => from !== "" && to !== "" && from <= to && charts.setCustom(from, to)}
            />
        </div>
    {/if}

    <span class="grow"></span>

    <Select
        variant="chip"
        caption="Account"
        value={charts.accountId}
        options={[
            { value: "", label: "All accounts" },
            ...finance.accounts.map((a) => ({ value: a.id, label: a.name })),
        ]}
        onchange={(id) => charts.setAccount(id)}
    />
    <Select
        variant="chip"
        caption="Tag"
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

    .picker {
        width: 17rem;
    }
</style>
