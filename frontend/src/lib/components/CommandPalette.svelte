<script lang="ts">
    import Search from "@lucide/svelte/icons/search";
    import { tick } from "svelte";
    import { goto } from "$app/navigation";
    import { backdrop, dialog } from "#lib/motion.ts";
    import { type Command, filterCommands } from "#lib/palette/commands.ts";
    import { palette } from "#lib/palette/palette.svelte.ts";
    import { sidebar } from "#lib/layout/current.ts";
    import { withTxState } from "#lib/finance/tx-query.ts";
    import { board, session } from "#lib/session/current.ts";
    import { withPanel } from "#lib/tasks/route.ts";

    /** The most task results the palette lists under the commands. */
    const maxTaskResults = 8;

    /** The text typed in the search field. */
    let query = $state("");

    /** The row the arrow keys are on. */
    let activeIndex = $state(0);

    let input = $state<HTMLInputElement>();

    /** Runs a command after closing the palette, so a dialog it opens is not covered by it. */
    function run(action: () => void): () => void {
        return () => {
            palette.close();
            action();
        };
    }

    const commands: Command[] = [
        {
            id: "add-task",
            group: "Create",
            label: "Add a task",
            keywords: "new create todo",
            run: run(() => void goto(`/${withPanel(new URLSearchParams(), { kind: "new" })}`)),
        },
        {
            id: "add-transaction",
            group: "Create",
            label: "Add a transaction",
            keywords: "new create money expense income",
            run: run(() => void goto(withTxState({ pathname: "/finance", search: "" }, { mode: "new" }))),
        },
        {
            id: "add-project",
            group: "Create",
            label: "Add a project",
            keywords: "new create",
            run: run(() => void goto("/projects?new")),
        },
        {
            id: "search-tasks",
            group: "Tasks",
            label: "Search tasks",
            keywords: "find filter",
            run: run(async () => {
                await goto("/list");
                await tick();
                document.getElementById("task-search")?.focus();
            }),
        },
        ...[
            { path: "/today", label: "Today" },
            { path: "/", label: "Tasks: board" },
            { path: "/list", label: "Tasks: list" },
            { path: "/gantt", label: "Tasks: Gantt" },
            { path: "/tags", label: "Tasks: tags" },
            { path: "/calendar", label: "Calendar" },
            { path: "/finance", label: "Finance" },
            { path: "/finance/charts", label: "Finance: charts" },
            { path: "/finance/budgets", label: "Finance: budgets" },
            { path: "/finance/manage", label: "Finance: manage" },
            { path: "/projects", label: "Projects" },
            { path: "/settings", label: "Settings" },
        ].map(
            ({ path, label }): Command => ({
                id: `go-${path}`,
                group: "Go to",
                label: `Go to ${label}`,
                run: run(() => void goto(path)),
            }),
        ),
        {
            id: "toggle-menu",
            group: "App",
            label: "Show or hide the menu",
            run: run(() => sidebar.toggle()),
        },
        {
            id: "sign-out",
            group: "App",
            label: "Sign out",
            run: run(() => void session.signOut()),
        },
    ];

    const matchingCommands = $derived(filterCommands(commands, query));

    /** The tasks whose title has the typed text, shown only once something is typed. */
    const matchingTasks = $derived.by((): Command[] => {
        const needle = query.trim().toLowerCase();

        if (needle === "") {
            return [];
        }

        return board.tasks
            .filter((task) => !board.isPending(task.id) && task.title.toLowerCase().includes(needle))
            .slice(0, maxTaskResults)
            .map((task) => ({
                id: `task-${task.id}`,
                group: "Tasks" as const,
                label: task.title,
                run: run(() => void goto(`/${withPanel(new URLSearchParams(), { kind: "view", taskId: task.id })}`)),
            }));
    });

    const rows = $derived([...matchingCommands, ...matchingTasks]);

    // A new search starts on the first row.
    $effect(() => {
        void query;
        activeIndex = 0;
    });

    // The field is focused as the palette opens, and the text from last time is cleared.
    $effect(() => {
        query = "";
        void tick().then(() => input?.focus());
    });

    /** Moves through the rows with the arrow keys, runs the active row on Enter and closes on Escape. */
    function onkeydown(event: KeyboardEvent) {
        if (event.key === "Escape") {
            event.preventDefault();
            palette.close();

            return;
        }

        if (event.key === "ArrowDown" || event.key === "ArrowUp") {
            event.preventDefault();

            if (rows.length === 0) {
                return;
            }

            const step = event.key === "ArrowDown" ? 1 : -1;

            activeIndex = (activeIndex + step + rows.length) % rows.length;
            document.getElementById(`palette-row-${activeIndex}`)?.scrollIntoView({ block: "nearest" });

            return;
        }

        if (event.key === "Enter") {
            event.preventDefault();
            rows[activeIndex]?.run();
        }
    }
</script>

<!-- The scrim closes the palette on a click, since nothing typed here is worth keeping. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="scrim" in:backdrop out:backdrop onclick={() => palette.close()}>
    <div
        class="palette"
        role="dialog"
        aria-modal="true"
        aria-label="Command palette"
        tabindex="-1"
        {onkeydown}
        onclick={(event) => event.stopPropagation()}
        in:dialog
        out:dialog
    >
        <label class="search">
            <Search size={16} aria-hidden="true" />
            <input
                bind:this={input}
                type="text"
                placeholder="Type a command or search tasks"
                aria-label="Type a command or search tasks"
                role="combobox"
                aria-expanded="true"
                aria-controls="palette-rows"
                bind:value={query}
            />
            <kbd>Esc</kbd>
        </label>

        <ul id="palette-rows" role="listbox">
            {#each rows as row, index (row.id)}
                {#if index === 0 || rows[index - 1]?.group !== row.group}
                    <li class="group" role="presentation">{row.group}</li>
                {/if}
                <li role="presentation">
                    <button
                        id="palette-row-{index}"
                        class="row"
                        class:active={index === activeIndex}
                        type="button"
                        role="option"
                        aria-selected={index === activeIndex}
                        onmousemove={() => (activeIndex = index)}
                        onclick={row.run}
                    >
                        {row.label}
                    </button>
                </li>
            {:else}
                <li class="none" role="presentation">Nothing matches "{query.trim()}".</li>
            {/each}
        </ul>
    </div>
</div>

<style>
    .scrim {
        position: fixed;
        inset: 0;
        z-index: 40;
        display: flex;
        align-items: flex-start;
        justify-content: center;
        padding: 6rem 1rem 1rem;
        background: color-mix(in srgb, var(--text) 50%, transparent);
    }

    /* A fixed height, so the palette does not grow and shrink as the results change. */
    .palette {
        display: flex;
        flex-direction: column;
        width: min(100%, 36rem);
        height: min(28rem, 100%);
        overflow: hidden;
        border: 1px solid var(--border);
        border-radius: var(--radius-large);
        background: var(--surface);
    }

    .search {
        display: flex;
        flex: none;
        align-items: center;
        gap: 0.625rem;
        padding: 0.875rem 1rem;
        border-bottom: 1px solid var(--border);
        color: var(--text-muted);
    }

    .search input {
        flex: 1;
        min-width: 0;
        border: 0;
        background: transparent;
        color: var(--text);
        font: inherit;
        outline: none;
    }

    kbd {
        padding: 0 0.3125rem;
        border: 1px solid var(--border);
        border-radius: 5px;
        font: inherit;
        font-size: var(--text-2xs);
    }

    ul {
        flex: 1;
        min-height: 0;
        margin: 0;
        padding: 0.375rem;
        overflow-y: auto;
        list-style: none;
    }

    .group {
        padding: 0.5rem 0.625rem 0.25rem;
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    .row {
        display: block;
        width: 100%;
        padding: 0.5rem 0.625rem;
        overflow: hidden;
        border: 0;
        border-radius: var(--radius);
        background: transparent;
        color: var(--text);
        text-align: left;
        text-overflow: ellipsis;
        white-space: nowrap;
        cursor: pointer;
    }

    .row.active {
        background: color-mix(in srgb, var(--accent) 14%, transparent);
    }

    .row:active {
        background: color-mix(in srgb, var(--accent) 26%, transparent);
    }

    .none {
        padding: 1rem 0.625rem;
        color: var(--text-muted);
    }
</style>
