<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import Play from "@lucide/svelte/icons/play";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { time } from "#lib/time/current.ts";
    import Select from "@odyssey/mochi/components/Select.svelte";

    let text = $state("");
    let task = $state("");
    let project = $state("");
    let { onstarted }: { onstarted?: () => void } = $props();

    let message = $state<string | null>(null);

    const taskOptions = $derived([
        { value: "", label: "No task" },
        ...board.tasks.map((item) => ({ value: item.id, label: item.title })),
    ]);

    const projectChoices = $derived(projectOptions(projects.items));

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
            onstarted?.();
        }
    }

</script>

<!-- The form that starts a timer. Timers that already run keep running. -->
<section class="bar" aria-label="Start a timer">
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
        padding: var(--space-3);
        border-radius: var(--radius-dialog);
        box-shadow: var(--shadow-card);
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
</style>
