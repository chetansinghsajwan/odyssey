<script lang="ts">
    import type { CalendarItem } from "#lib/calendar/items.ts";
    import type { IsoDate } from "@odyssey/mochi/dates.ts";
    import MoneyChip from "./MoneyChip.svelte";
    import TaskChip from "./TaskChip.svelte";

    let { item, date }: { item: CalendarItem; date: IsoDate } = $props();
</script>

{#if item.kind === "task"}
    <TaskChip {item} {date} />
{:else}
    <MoneyChip {item} {date} />
{/if}
