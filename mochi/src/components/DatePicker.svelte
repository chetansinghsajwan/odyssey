<script lang="ts">
    import { CalendarDate, type DateValue, parseDate } from "@internationalized/date";
    import CalendarDays from "@lucide/svelte/icons/calendar-days";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { Calendar, Popover } from "bits-ui";
    import { formatDayWithYear, type IsoDate, todayDate } from "../dates.ts";

    let {
        value = $bindable(""),
        min = "",
        max = "",
        required = false,
        label,
    }: {
        /** The chosen date, or an empty text for none. */
        value: IsoDate;
        min?: IsoDate;
        max?: IsoDate;
        /** A form will not send without a date. */
        required?: boolean;
        /** The name a screen reader announces, when the picker has no label around it. */
        label?: string;
    } = $props();

    let isOpen = $state(false);
    let trigger = $state<HTMLButtonElement | null>(null);

    const today = todayDate();

    /** The calendar speaks dates of its own, so the app's ISO text is converted at this edge. */
    const toDate = (day: IsoDate): CalendarDate | undefined => (day === "" ? undefined : parseDate(day));

    function pick(day: IsoDate) {
        value = day;
        isOpen = false;
        trigger?.focus();
    }
</script>

<div class="date">
    <Popover.Root bind:open={isOpen}>
        <Popover.Trigger bind:ref={trigger} class="trigger" aria-label={label}>
            <span class="text" class:empty={value === ""}>
                {value === "" ? "Pick a date" : formatDayWithYear(value)}
            </span>
            <CalendarDays size={16} aria-hidden="true" />
        </Popover.Trigger>

        <Popover.Portal>
            <Popover.Content class="calendar" sideOffset={4} align="start" aria-label="Choose a date">
                <Calendar.Root
                    type="single"
                    weekStartsOn={1}
                    weekdayFormat="short"
                    fixedWeeks
                    value={toDate(value)}
                    placeholder={toDate(value ?? today) ?? parseDate(today)}
                    minValue={toDate(min)}
                    maxValue={toDate(max)}
                    onValueChange={(next: DateValue | undefined) => next && pick(next.toString())}
                >
                    {#snippet children({ months, weekdays })}
                        <Calendar.Header class="cal-head">
                            <Calendar.PrevButton class="cal-step" aria-label="Previous month">
                                <ChevronLeft size={16} aria-hidden="true" />
                            </Calendar.PrevButton>
                            <Calendar.Heading class="cal-title" />
                            <Calendar.NextButton class="cal-step" aria-label="Next month">
                                <ChevronRight size={16} aria-hidden="true" />
                            </Calendar.NextButton>
                        </Calendar.Header>

                        {#each months as month (month.value.toString())}
                            <Calendar.Grid class="cal-grid">
                                <Calendar.GridHead>
                                    <Calendar.GridRow class="cal-row">
                                        {#each weekdays as weekday (weekday)}
                                            <Calendar.HeadCell class="cal-weekday">{weekday.slice(0, 2)}</Calendar.HeadCell>
                                        {/each}
                                    </Calendar.GridRow>
                                </Calendar.GridHead>
                                <Calendar.GridBody>
                                    {#each month.weeks as week, index (index)}
                                        <Calendar.GridRow class="cal-row">
                                            {#each week as date (date.toString())}
                                                <Calendar.Cell {date} month={month.value} class="cal-cell">
                                                    <Calendar.Day class="cal-day" />
                                                </Calendar.Cell>
                                            {/each}
                                        </Calendar.GridRow>
                                    {/each}
                                </Calendar.GridBody>
                            </Calendar.Grid>
                        {/each}
                    {/snippet}
                </Calendar.Root>

                <div class="cal-foot">
                    <button class="cal-link" type="button" disabled={(min !== "" && today < min) || (max !== "" && today > max)} onclick={() => pick(today)}>Today</button>
                    {#if !required && value !== ""}
                        <button class="cal-link" type="button" onclick={() => pick("")}>Clear</button>
                    {/if}
                </div>
            </Popover.Content>
        </Popover.Portal>
    </Popover.Root>

    <!-- The browser checks a required date through this hidden field, which sends focus to the button. -->
    <input
        class="proxy"
        type="text"
        tabindex="-1"
        aria-hidden="true"
        {required}
        {value}
        onfocus={() => trigger?.focus()}
        oninput={() => {}}
    />
</div>

<style>
    .date {
        position: relative;
    }

    :global(.trigger) {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-2);
        width: 100%;
        padding: var(--space-2) var(--space-2);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text);
        text-align: left;
        white-space: nowrap;
        cursor: pointer;
    }

    :global(.trigger:focus-visible),
    :global(.trigger[data-state="open"]) {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }

    :global(.trigger svg) {
        flex: none;
        color: var(--text-muted);
    }

    .text.empty {
        color: var(--text-muted);
    }

    .proxy {
        position: absolute;
        bottom: 0;
        left: 0;
        width: 100%;
        height: 1px;
        padding: 0;
        border: 0;
        opacity: 0;
        pointer-events: none;
    }
</style>
