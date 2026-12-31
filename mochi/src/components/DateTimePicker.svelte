<script lang="ts">
    import { Time } from "@internationalized/date";
    import { TimeField } from "bits-ui";
    import { defaultTime, joinDateTime, splitDateTime } from "../date-time.ts";
    import { pad } from "../pad.ts";
    import DatePicker from "./DatePicker.svelte";

    let {
        value = $bindable(""),
        label,
    }: {
        /** A `2026-12-15T09:30` value, or an empty text for none. */
        value: string;
        label: string;
    } = $props();

    const parts = $derived(splitDateTime(value));

    /** The time field speaks times of its own, so the parts are converted at this edge. */
    const time = $derived(new Time(Number(parts.hour || defaultTime.slice(0, 2)), Number(parts.minute || defaultTime.slice(3))));

    /** Changes one part and keeps the rest. Choosing a date with no time yet gives the default time. */
    function change(part: Partial<typeof parts>) {
        value = joinDateTime({ ...parts, ...part });
    }
</script>

<div class="row">
    <div class="date">
        <DatePicker label="{label} date" bind:value={() => parts.date, (date) => change({ date })} />
    </div>

    <TimeField.Root
        hourCycle={24}
        locale="en-GB"
        disabled={parts.date === ""}
        bind:value={() => time, (next) => next && change({ hour: pad(next.hour), minute: pad(next.minute) })}
    >
        <TimeField.Input class="field-box time" aria-label="{label} time">
            {#snippet children({ segments })}
                {#each segments as { part, value: text }, index (index)}
                    <TimeField.Segment {part} class="segment">{text}</TimeField.Segment>
                {/each}
            {/snippet}
        </TimeField.Input>
    </TimeField.Root>
</div>

<style>
    /* The time drops under the date when the row is too narrow for both. */
    .row {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .date {
        flex: 1 1 11rem;
        min-width: 0;
    }

    .row :global(.time) {
        width: auto;
        gap: 0;
    }

    .row :global(.time[data-disabled]) {
        opacity: 0.5;
    }
</style>
