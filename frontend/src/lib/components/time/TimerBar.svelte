<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import Play from "@lucide/svelte/icons/play";
    import Square from "@lucide/svelte/icons/square";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { formatClock } from "#lib/time/durations.ts";
    import { time } from "#lib/time/current.ts";
    import ProjectBadge from "../projects/ProjectBadge.svelte";
    import Select from "@odyssey/mochi/components/Select.svelte";

    let text = $state("");
    let task = $state("");
    let project = $state("");
    let message = $state<string | null>(null);

    /** The current moment, moved on every second while a timer runs so the clock ticks. */
    let now = $state(Date.now());

    const running = $derived(time.running);
    const elapsed = $derived(running ? (now - new Date(running.startedAt).getTime()) / 1000 : 0);

    const taskOptions = $derived([
        { value: "", label: "No task" },
        ...board.tasks.map((item) => ({ value: item.id, label: item.title })),
    ]);

    const projectChoices = $derived(projectOptions(projects.items));

    $effect(() => {
        if (!running) {
            return;
        }

        now = Date.now();
        const handle = setInterval(() => (now = Date.now()), 1000);

        return () => clearInterval(handle);
    });

    /** Starts a timer with the typed description and task. */
    async function start() {
        const answer = await time.start({
            description: text.trim(),
            taskId: task === "" ? undefined : task,
            projectId: project === "" ? undefined : project,
        });

        message = answer.ok ? null : answer.message;

        if (answer.ok) {
            text = "";
            task = "";
            project = "";
        }
    }

    /** Stops the running timer. */
    async function stop() {
        if (!running) {
            return;
        }

        const answer = await time.stop(running.id);
        message = answer.ok ? null : answer.message;
    }
</script>

<section class="bar" aria-label="Timer">
    {#if running}
        <div class="what">
            <span class="title">{running.description || "No description"}</span>
            {#if running.taskId}
                <span class="muted">{board.taskById(running.taskId)?.title ?? ""}</span>
            {/if}
            <ProjectBadge projectId={running.projectId} />
        </div>
        <span class="clock" role="timer" aria-live="off">{formatClock(elapsed)}</span>
        <Button onclick={stop}><Square size={16} /> Stop</Button>
    {:else}
        <form
            class="start"
            onsubmit={(event) => {
                event.preventDefault();
                void start();
            }}
        >
            <input aria-label="Description" bind:value={text} maxlength="500" placeholder="What are you working on?" />
            <Select bind:value={task} options={taskOptions} label="Task" variant="field" />
            <Select bind:value={project} options={projectChoices} label="Project" variant="field" />
            <Button type="submit"><Play size={16} /> Start</Button>
        </form>
    {/if}

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}
</section>

<style>
    .bar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-3);
        margin-bottom: var(--space-6);
        padding: var(--space-3);
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    .start {
        display: flex;
        flex: 1;
        flex-wrap: wrap;
        gap: var(--space-2);
    }

    .start input {
        flex: 1;
        min-width: 12rem;
    }

    .start :global(.select.as-field) {
        width: auto;
    }

    .what {
        display: flex;
        flex: 1;
        flex-direction: column;
        min-width: 0;
    }

    .title {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .muted {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .clock {
        font-size: var(--text-lg, 1.25rem);
        font-variant-numeric: tabular-nums;
    }
</style>
