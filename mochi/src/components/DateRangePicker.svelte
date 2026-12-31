<script lang="ts">
    import { type DateValue, parseDate } from "@internationalized/date";
    import CalendarDays from "@lucide/svelte/icons/calendar-days";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { DateRangePicker } from "bits-ui";
    import type { IsoDate } from "../dates.ts";

    let {
        start = $bindable(""),
        end = $bindable(""),
        label,
        onchange,
    }: {
        /** The first day, or an empty text for none. Either end can be set without the other. */
        start: IsoDate;
        /** The last day, or an empty text for none. */
        end: IsoDate;
        /** The name a screen reader announces for the whole range. */
        label: string;
        /** Called after either end changes, with both ends. */
        onchange?: (start: IsoDate, end: IsoDate) => void;
    } = $props();

    /** The picker speaks dates of its own, so the app's ISO text is converted at this edge. */
    const toDate = (day: IsoDate): DateValue | undefined => (day === "" ? undefined : parseDate(day));
    const toIso = (day: DateValue | undefined): IsoDate => day?.toString() ?? "";

    // shortcut: bits-ui syncs only `value` from outside, and drops an end without a start;
    // the ends come in once at mount and then change only through this picker.
    function setStart(day: DateValue | undefined) {
        if (toIso(day) !== start) {
            start = toIso(day);
            onchange?.(start, end);
        }
    }

    function setEnd(day: DateValue | undefined) {
        if (toIso(day) !== end) {
            end = toIso(day);
            onchange?.(start, end);
        }
    }
</script>

<DateRangePicker.Root
    weekStartsOn={1}
    weekdayFormat="short"
    fixedWeeks
    locale="en-GB"
    value={{ start: toDate(start), end: toDate(end) }}
    onStartValueChange={setStart}
    onEndValueChange={setEnd}
>
    <div class="field-box range" role="group" aria-label={label}>
        {#each ["start", "end"] as const as type (type)}
            <DateRangePicker.Input {type} class="ends" aria-label={type === "start" ? "From" : "To"}>
                {#snippet children({ segments })}
                    {#each segments as { part, value }, index (index)}
                        <DateRangePicker.Segment {part} class="segment">{value}</DateRangePicker.Segment>
                    {/each}
                {/snippet}
            </DateRangePicker.Input>
            {#if type === "start"}
                <span class="dash" aria-hidden="true">–</span>
            {/if}
        {/each}

        <DateRangePicker.Trigger class="open" aria-label="Choose dates">
            <CalendarDays size={16} aria-hidden="true" />
        </DateRangePicker.Trigger>
    </div>

    <DateRangePicker.Content class="calendar" sideOffset={4} align="start">
        <DateRangePicker.Calendar>
            {#snippet children({ months, weekdays })}
                <DateRangePicker.Header class="cal-head">
                    <DateRangePicker.PrevButton class="cal-step" aria-label="Previous month">
                        <ChevronLeft size={16} aria-hidden="true" />
                    </DateRangePicker.PrevButton>
                    <DateRangePicker.Heading class="cal-title" />
                    <DateRangePicker.NextButton class="cal-step" aria-label="Next month">
                        <ChevronRight size={16} aria-hidden="true" />
                    </DateRangePicker.NextButton>
                </DateRangePicker.Header>

                {#each months as month (month.value.toString())}
                    <DateRangePicker.Grid class="cal-grid">
                        <DateRangePicker.GridHead>
                            <DateRangePicker.GridRow class="cal-row">
                                {#each weekdays as weekday (weekday)}
                                    <DateRangePicker.HeadCell class="cal-weekday">{weekday.slice(0, 2)}</DateRangePicker.HeadCell>
                                {/each}
                            </DateRangePicker.GridRow>
                        </DateRangePicker.GridHead>
                        <DateRangePicker.GridBody>
                            {#each month.weeks as week, index (index)}
                                <DateRangePicker.GridRow class="cal-row">
                                    {#each week as date (date.toString())}
                                        <DateRangePicker.Cell {date} month={month.value} class="cal-cell">
                                            <DateRangePicker.Day class="cal-day" />
                                        </DateRangePicker.Cell>
                                    {/each}
                                </DateRangePicker.GridRow>
                            {/each}
                        </DateRangePicker.GridBody>
                    </DateRangePicker.Grid>
                {/each}
            {/snippet}
        </DateRangePicker.Calendar>
    </DateRangePicker.Content>
</DateRangePicker.Root>

<style>
    .range :global(.ends) {
        display: flex;
    }

    .dash {
        color: var(--text-muted);
    }

    .range :global(.open) {
        display: inline-flex;
        margin-left: auto;
        padding: 0;
        border: 0;
        background: transparent;
        color: var(--text-muted);
        cursor: pointer;
    }

    .range :global(.open:focus-visible) {
        outline: 2px solid var(--accent);
        outline-offset: 2px;
        border-radius: 4px;
    }
</style>
