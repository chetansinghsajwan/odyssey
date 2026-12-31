<script lang="ts">
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { addMonths, formatMonth, type IsoMonth } from "@odyssey/mochi/dates.ts";

    let { month, onchange }: { month: IsoMonth; onchange: (month: IsoMonth) => void } = $props();
</script>

<div class="month">
    <button
        class="icon-button"
        type="button"
        aria-label="Previous month"
        onclick={() => onchange(addMonths(month, -1))}
    >
        <ChevronLeft size={16} aria-hidden="true" />
    </button>

    <h2 aria-live="polite">{formatMonth(month)}</h2>

    <button
        class="icon-button"
        type="button"
        aria-label="Next month"
        onclick={() => onchange(addMonths(month, 1))}
    >
        <ChevronRight size={16} aria-hidden="true" />
    </button>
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
