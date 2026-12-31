<script lang="ts">
    import LoadError from "@odyssey/mochi/components/LoadError.svelte";
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import Copy from "@lucide/svelte/icons/copy";
    import Flame from "@lucide/svelte/icons/flame";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Plus from "@lucide/svelte/icons/plus";
    import Trash from "@lucide/svelte/icons/trash";
    import { formatDayMonth, todayDate, weekdayOf } from "@odyssey/mochi/dates.ts";
    import { rightClick } from "@odyssey/mochi/context-menu/action.ts";
    import { copyText } from "#lib/context-menu/clipboard.ts";
    import type { MenuItem } from "@odyssey/mochi/context-menu/items.ts";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";
    import { lastDays, streakOf } from "#lib/habits/days.ts";
    import { habits } from "#lib/habits/current.ts";
    import type { Habit } from "#lib/habits/habits.svelte.ts";
    import { mood } from "#lib/mood/current.ts";
    import { levelNames, type MoodEntry } from "#lib/mood/mood.svelte.ts";
    import { formatDay } from "#lib/tasks/format.ts";

    /** How many days the habit grid shows. */
    const shownDays = 7;

    const today = $derived(todayDate());
    const days = $derived(lastDays(shownDays, today));

    let newHabit = $state("");
    let moodNote = $state("");

    /** The message about a failed action, or null. */
    let message = $state<string | null>(null);

    /** Shows the message of a failed outcome, and clears it after a good one. */
    function report(answer: { ok: true } | { ok: false; message: string }) {
        message = answer.ok ? null : answer.message;
    }

    /** Adds the habit that was typed. */
    async function addHabit() {
        const name = newHabit.trim();

        if (name === "") {
            return;
        }

        const answer = await habits.create(name);
        report(answer);

        if (answer.ok) {
            newHabit = "";
        }
    }

    /** Logs a mood now, with the note that was typed. */
    async function logMood(level: number) {
        const answer = await mood.create({ level, note: moodNote });
        report(answer);

        if (answer.ok) {
            moodNote = "";
        }
    }

    /** Asks before removing a habit, because its history goes with it. */
    async function removeHabit(habit: Habit) {
        if (await ask(`Delete "${habit.name}"? Its history is no longer shown.`)) {
            report(await habits.delete(habit.id));
        }
    }

    /** Asks for a new name and renames the habit. */
    async function renameHabit(habit: Habit) {
        const name = prompt("New name for the habit", habit.name)?.trim();

        if (name && name !== habit.name) {
            report(await habits.rename(habit.id, name));
        }
    }

    /** The right-click menu of a habit: rename it, copy its name, or delete it. */
    function menuOf(habit: Habit): MenuItem[] {
        return [
            { type: "item", label: "Rename", icon: Pencil, onselect: () => renameHabit(habit) },
            { type: "item", label: "Copy name", icon: Copy, onselect: async () => void (await copyText(habit.name)) },
            { type: "separator" },
            { type: "item", label: "Delete", icon: Trash, danger: true, onselect: () => removeHabit(habit) },
        ];
    }

    /** Writes when a mood was logged, such as `Today, 9:42 am`. */
    function loggedText(entry: MoodEntry): string {
        const moment = new Date(entry.loggedAt);
        const time = moment.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
        const day = todayDate(moment);

        return day === today ? `Today, ${time}` : `${formatDay(entry.loggedAt)}, ${time}`;
    }
</script>

<svelte:head>
    <title>Habits - Odyssey</title>
</svelte:head>

<PageHeader title="Habits and mood" />

<div class="page">
    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}

    <section class="card" aria-labelledby="mood-title">
        <h2 id="mood-title">How do you feel?</h2>

        <div class="levels" role="group" aria-label="Log your mood now">
            {#each levelNames as name, index (name)}
                <button class="level" style:--level={index + 1} type="button" onclick={() => logMood(index + 1)}>
                    <strong>{index + 1}</strong>
                    {name}
                </button>
            {/each}
        </div>

        <input class="note" type="text" maxlength="1000" placeholder="Add a note to the next mood (optional)" aria-label="Mood note" bind:value={moodNote} />

        {#if mood.state === "failed"}
            <p class="form-error" role="alert">{mood.message}</p>
        {:else if mood.items.length > 0}
            <ul class="entries">
                {#each mood.items.slice(0, 8) as entry (entry.id)}
                    <li>
                        <span class="pill" style:--level={entry.level}>{entry.level} {levelNames[entry.level - 1]}</span>
                        <span class="when">{loggedText(entry)}</span>
                        <span class="text">{entry.note}</span>
                        <IconButton icon={Trash} label="Delete mood entry" kind="danger" onclick={async () => report(await mood.delete(entry.id))} />
                    </li>
                {/each}
            </ul>
        {/if}
    </section>

    <section class="card" aria-labelledby="habits-title">
        <h2 id="habits-title">Habits</h2>

        <form
            class="add"
            onsubmit={(event) => {
                event.preventDefault();
                void addHabit();
            }}
        >
            <input type="text" maxlength="100" placeholder="New habit, such as Read 20 pages" aria-label="New habit" bind:value={newHabit} />
            <button type="submit" disabled={newHabit.trim() === ""}>
                <Plus size={16} aria-hidden="true" />
                Add
            </button>
        </form>

        {#if habits.state === "failed"}
            <LoadError message={habits.message} retry={() => habits.retry()} />
        {:else if habits.state !== "ready"}
            <Skeleton />
        {:else if habits.items.length === 0}
            <p class="muted">No habits yet. Add one above and tick it each day.</p>
        {:else}
            <div class="grid" style:--days={shownDays}>
                <span></span>
                {#each days as day (day)}
                    <span class="day" class:today={day === today} title={formatDayMonth(day)}>{weekdayOf(day).slice(0, 3)}</span>
                {/each}
                <span></span>

                {#each habits.items as habit (habit.id)}
                    {@const streak = streakOf(habit.doneOn, today)}
                    <span class="name" use:rightClick={() => menuOf(habit)}>{habit.name}</span>
                    {#each days as day (day)}
                        {@const done = habit.doneOn.includes(day)}
                        <button
                            class="box"
                            class:done
                            type="button"
                            role="checkbox"
                            aria-checked={done}
                            aria-label="{habit.name} on {formatDayMonth(day)}"
                            onclick={async () => report(await habits.toggle(habit, day))}
                        ></button>
                    {/each}
                    <span class="end">
                        <span class="streak" title="Days in a row" class:off={streak === 0}>
                            <Flame size={14} aria-hidden="true" />
                            {streak}
                        </span>
                        <IconButton icon={Trash} label="Delete habit" kind="danger" onclick={() => removeHabit(habit)} />
                    </span>
                {/each}
            </div>
        {/if}
    </section>
</div>

<style>
    .page {
        display: flex;
        flex-direction: column;
        gap: var(--space-6);
        max-width: 48rem;
    }

    .card {
        padding: var(--space-4);
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    h2 {
        margin: 0 0 var(--space-3);
        font-size: var(--text-md);
    }

    .muted {
        color: var(--text-muted);
    }

    .levels {
        display: grid;
        grid-template-columns: repeat(5, 1fr);
        gap: var(--space-2);
    }

    /* The level runs from a cool tone at 1 to the accent at 5. */
    .level,
    .pill {
        --tone: color-mix(in srgb, var(--accent) calc(var(--level) * 20%), var(--text-muted));
    }

    .level {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-2) var(--space-1);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: transparent;
        color: var(--text);
        font-size: var(--text-sm);
        cursor: pointer;
    }

    .level strong {
        color: var(--tone);
        font-size: var(--text-lg);
    }

    @media (hover: hover) {
        .level:hover {
            border-color: var(--tone);
            background: color-mix(in srgb, var(--tone) 10%, transparent);
        }
    }

    .note {
        width: 100%;
        margin-top: var(--space-2);
    }

    .entries {
        margin: var(--space-3) 0 0;
        padding: 0;
        list-style: none;
    }

    /* A narrow list leaves out the note. */
    .entries {
        container-type: inline-size;
    }

    .entries li {
        display: grid;
        grid-template-columns: 6rem minmax(0, 1fr) auto;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-1) 0;
        border-top: 1px solid var(--border);
        font-size: var(--text-sm);
    }

    .pill {
        color: var(--tone);
        font-weight: 600;
    }

    .when {
        color: var(--text-muted);
    }

    .text {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .add {
        display: flex;
        gap: var(--space-2);
        margin-bottom: var(--space-3);
    }

    .add input {
        flex: 1;
    }

    .grid {
        display: grid;
        grid-template-columns: minmax(0, 1fr) repeat(var(--days), 2rem) auto;
        align-items: center;
        gap: var(--space-1) var(--space-2);
    }

    .day {
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-align: center;
    }

    .day.today {
        color: var(--accent);
        font-weight: 600;
    }

    .name {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .box {
        width: 1.5rem;
        height: 1.5rem;
        justify-self: center;
        padding: 0;
        border: 1.5px solid var(--border);
        border-radius: 6px;
        background: transparent;
        cursor: pointer;
    }

    @media (hover: hover) {
        .box:hover {
            border-color: var(--success);
        }
    }

    .box.done {
        border-color: var(--success);
        background: var(--success);
    }

    .end {
        display: inline-flex;
        align-items: center;
        justify-content: flex-end;
        gap: var(--space-1);
    }

    .streak {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        min-width: 2.25rem;
        color: var(--accent);
        font-size: var(--text-sm);
        font-weight: 600;
    }

    .streak.off {
        color: var(--text-muted);
        font-weight: 400;
    }

    .entries .text {
        display: none;
    }

    @container (min-width: 36rem) {
        .entries li {
            grid-template-columns: 6.5rem 9rem minmax(0, 1fr) auto;
        }

        .entries .text {
            display: block;
        }
    }
</style>
