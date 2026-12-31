<script lang="ts">
    import Pause from "@lucide/svelte/icons/pause";
    import Play from "@lucide/svelte/icons/play";
    import Square from "@lucide/svelte/icons/square";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import { board } from "#lib/session/current.ts";
    import { formatClock, timerSeconds } from "#lib/time/durations.ts";
    import { time } from "#lib/time/current.ts";
    import type { TimeEntry } from "#lib/time/time.svelte.ts";
    import ProjectBadge from "../projects/ProjectBadge.svelte";

    let { timer, now }: { timer: TimeEntry; now: number } = $props();

    let message = $state<string | null>(null);
    let isBusy = $state(false);

    const isPaused = $derived(timer.pausedAt !== undefined);
    const what = $derived(timer.description || "No description");
    const taskTitle = $derived(timer.taskId ? board.taskById(timer.taskId)?.title : undefined);
    const since = $derived(
        new Date(timer.startedAt).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" }),
    );

    /** Runs a pause, resume or stop, and shows why it failed. */
    async function act(change: (id: string) => ReturnType<typeof time.stop>) {
        isBusy = true;
        const answer = await change(timer.id);
        isBusy = false;
        message = answer.ok ? null : answer.message;
    }
</script>

<!-- One running timer: its clock, pause or resume, and stop. A paused clock stands still and dims. -->
<article class="timer" class:paused={isPaused} aria-label={what}>
    <div class="top">
        <span class="clock-box">
            <span class="state">
                <i aria-hidden="true"></i>
                {isPaused ? "Paused" : `Since ${since}`}
            </span>
            <span class="clock" role="timer" aria-live="off">{formatClock(timerSeconds(timer, now))}</span>
        </span>

        {#if isPaused}
            <Button round icon={Play} label="Resume {what}" disabled={isBusy} onclick={() => act((id) => time.resume(id))} />
        {:else}
            <Button round icon={Pause} label="Pause {what}" disabled={isBusy} onclick={() => act((id) => time.pause(id))} />
        {/if}
        <Button round icon={Square} label="Stop {what}" kind="primary" disabled={isBusy} onclick={() => act((id) => time.stop(id))} />
    </div>

    <span class="what">{what}</span>

    {#if taskTitle || timer.projectId}
        <span class="pills">
            {#if taskTitle}
                <span class="pill">{taskTitle}</span>
            {/if}
            <ProjectBadge projectId={timer.projectId} />
        </span>
    {/if}

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}
</article>

<style>
    /* Not .card: forms.css gives that a border. */
    .timer {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        padding: var(--space-4) var(--space-4) var(--space-4) calc(var(--space-4) + var(--space-1));
        border-radius: 24px;
        background: var(--surface);
        box-shadow: var(--shadow-card);
    }

    .top {
        display: flex;
        align-items: center;
        gap: var(--space-2);
    }

    .clock-box {
        display: flex;
        flex: 1;
        flex-direction: column;
        min-width: 0;
    }

    .state {
        display: inline-flex;
        align-items: center;
        gap: 6px;
        color: var(--accent);
        font-size: 0.8125rem;
        font-weight: 600;
    }

    .state i {
        width: 0.4375rem;
        height: 0.4375rem;
        border-radius: 50%;
        background: currentColor;
    }

    .clock {
        font-size: 2.125rem;
        font-weight: 300;
        line-height: 1.1;
        letter-spacing: -0.02em;
        font-variant-numeric: tabular-nums;
    }

    .paused .state,
    .paused .clock {
        color: var(--text-muted);
    }

    .what {
        overflow-wrap: anywhere;
        font-size: 1.0625rem;
        font-weight: 600;
    }

    .top :global(.icon-button.round) {
        width: 3.5rem;
        height: 3.5rem;
    }

    /* Pause, play and stop read as solid shapes. */
    .top :global(.icon-button svg) {
        fill: currentColor;
    }

    .pills {
        display: flex;
        flex-wrap: wrap;
        gap: 6px;
    }

    .pills :global(.badge),
    .pill {
        height: 1.75rem;
        padding: 0 var(--space-3);
    }

    .pill {
        display: inline-flex;
        align-items: center;
        max-width: 100%;
        border: 1px solid var(--border);
        border-radius: 999px;
        font-size: var(--text-sm);
    }

    .form-error {
        margin: 0;
    }
</style>
