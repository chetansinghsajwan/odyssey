<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { addMonths, formatMonth, type IsoMonth } from "@odyssey/mochi/dates.ts";

    let { month, onchange }: { month: IsoMonth; onchange: (month: IsoMonth) => void } = $props();
</script>

<div class="month">
    <Button icon={ChevronLeft} label="Previous month" small onclick={() => onchange(addMonths(month, -1))} />

    <h2 aria-live="polite">{formatMonth(month)}</h2>

    <Button icon={ChevronRight} label="Next month" small onclick={() => onchange(addMonths(month, 1))} />
</div>

<style>
    .month {
        display: flex;
        align-items: center;
        gap: var(--space-2);
    }

    h2 {
        min-width: 9rem;
        margin: 0;
        font-size: var(--text-md);
        text-align: center;
    }
</style>
