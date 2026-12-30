<script lang="ts">
    import { joinDateTime, splitDateTime, twoDigits } from "#lib/date-time.ts";
    import DatePicker from "./DatePicker.svelte";
    import Select from "./Select.svelte";

    let {
        value = $bindable(""),
        label,
    }: {
        /** A `2026-12-15T09:30` value, or an empty text for none. */
        value: string;
        label: string;
    } = $props();

    const hours = twoDigits(24).map((hour) => ({ value: hour, label: hour }));
    const minutes = twoDigits(60).map((minute) => ({ value: minute, label: minute }));

    const parts = $derived(splitDateTime(value));

    /** Changes one part and keeps the rest. Choosing a date with no time yet gives the default time. */
    function change(part: Partial<typeof parts>) {
        value = joinDateTime({ ...parts, ...part });
    }
</script>

<div class="row">
    <div class="date">
        <DatePicker label="{label} date" bind:value={() => parts.date, (date) => change({ date })} />
    </div>

    <div class="time" class:off={parts.date === ""}>
        <Select
            label="{label} hour"
            options={hours}
            value={parts.hour || "09"}
            onchange={(hour) => change({ hour })}
        />
        <span class="colon" aria-hidden="true">:</span>
        <Select
            label="{label} minute"
            options={minutes}
            value={parts.minute || "00"}
            onchange={(minute) => change({ minute })}
        />
    </div>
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

    .time {
        display: flex;
        align-items: center;
        gap: var(--space-1);
    }

    .time.off {
        opacity: 0.5;
        pointer-events: none;
    }

    .colon {
        color: var(--text-muted);
    }
</style>
