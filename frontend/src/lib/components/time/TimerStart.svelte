<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import Play from "@lucide/svelte/icons/play";
    import X from "@lucide/svelte/icons/x";
    import Dialog from "@odyssey/mochi/components/Dialog.svelte";
    import DialogHeader from "@odyssey/mochi/components/DialogHeader.svelte";
    import { projectOptions } from "#lib/projects/colors.ts";
    import { projects } from "#lib/projects/current.ts";
    import { board } from "#lib/session/current.ts";
    import { time } from "#lib/time/current.ts";
    import Select from "@odyssey/mochi/components/Select.svelte";

    let text = $state("");
    let task = $state("");
    let project = $state("");
    let {
        onstarted,
        onclose,
    }: {
        /** Runs once the timer started, so the owner can close the dialog. */
        onstarted: () => void;
        /** Closes the dialog without starting a timer. */
        onclose: () => void;
    } = $props();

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
            onstarted();
        }
    }

</script>

<!-- The dialog that starts a timer. Timers that already run keep running. -->
<Dialog {onclose} label="Start a timer" width="min(100% - 3rem, 35rem)" sheet>
    <DialogHeader>
        {#snippet left()}
            <Button round icon={X} label="Close" hint="Esc" onclick={onclose} />
        {/snippet}
    </DialogHeader>

    <form
        class="start"
        onsubmit={(event) => {
            event.preventDefault();
            void start();
        }}
    >
        <h2>Start a timer</h2>
        <input aria-label="Description" bind:value={text} maxlength="500" placeholder="What are you working on?" />
        <Select bind:value={task} options={taskOptions} label="Task" variant="field" />
        <Select bind:value={project} options={projectChoices} label="Project" variant="field" />

        {#if message}
            <p class="form-error" role="alert">{message}</p>
        {/if}

        <div class="actions">
            <Button type="submit"><Play size={16} aria-hidden="true" /> Start</Button>
        </div>
    </form>
</Dialog>

<style>
    .start {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        padding: var(--space-4) var(--space-4) max(var(--space-6), env(safe-area-inset-bottom));
    }

    h2 {
        margin: 0;
        font-size: var(--text-xl);
        font-weight: 600;
        line-height: 1.2;
    }

    .actions {
        display: flex;
        justify-content: flex-end;
    }
</style>
