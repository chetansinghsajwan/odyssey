<script lang="ts">
    import Play from "@lucide/svelte/icons/play";
    import { time } from "#lib/time/current.ts";
    import TimerCard from "./TimerCard.svelte";
    import TimerStart from "./TimerStart.svelte";

    let { now }: { now: number } = $props();

    /** True while the form for another timer is open under the running ones. */
    let isStarting = $state(false);

    const count = $derived(time.timers.length);
</script>

<!-- The timers that run now, each on its own card, and a button that opens the form for one more. -->
<section class="running" aria-labelledby={count > 0 ? "running-title" : undefined} aria-label={count > 0 ? undefined : "Timers"}>
    {#if count > 0}
        <h2 id="running-title">
            Running
            <span class="count">{count} {count === 1 ? "timer" : "timers"}</span>
        </h2>

        {#each time.timers as timer (timer.id)}
            <TimerCard {timer} {now} />
        {/each}
    {/if}

    {#if isStarting}
        <TimerStart onstarted={() => (isStarting = false)} />
    {:else}
        <button class="another" type="button" onclick={() => (isStarting = true)}>
            <Play size={18} aria-hidden="true" />
            {count > 0 ? "Start another timer" : "Start a timer"}
        </button>
    {/if}
</section>

<style>
    .running {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
    }

    h2 {
        display: flex;
        align-items: center;
        justify-content: space-between;
        margin: 0;
        padding: 0 var(--space-1);
        font-size: var(--text-md);
    }

    .count {
        padding: 2px 10px;
        border-radius: 999px;
        background: color-mix(in srgb, var(--accent) 16%, var(--surface));
        color: color-mix(in srgb, var(--accent) 75%, var(--text));
        font-weight: 600;
        font-size: var(--text-sm);
    }

    .another {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: var(--space-2);
        height: 3rem;
        border: 1px solid var(--border);
        border-radius: 999px;
        background: color-mix(in srgb, var(--surface) 60%, transparent);
        color: var(--text);
        font: inherit;
        font-weight: 600;
        cursor: pointer;
    }
</style>
