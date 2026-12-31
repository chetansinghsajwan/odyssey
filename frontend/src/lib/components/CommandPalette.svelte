<script lang="ts">
    import Search from "@lucide/svelte/icons/search";
    import { Command as Cmd } from "bits-ui";
    import { tick } from "svelte";
    import { goto } from "$app/navigation";
    import { type Command, filterCommands } from "#lib/palette/commands.ts";
    import { palette } from "#lib/palette/palette.svelte.ts";
    import { sidebar } from "#lib/layout/current.ts";
    import { withTxState } from "#lib/finance/tx-query.ts";
    import { board, session } from "#lib/session/current.ts";
    import { withPanel } from "#lib/tasks/route.ts";
    import Dialog from "@odyssey/mochi/components/Dialog.svelte";

    /** The most task results the palette lists under the commands. */
    const maxTaskResults = 8;

    /** The text typed in the search field. */
    let query = $state("");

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
            run: run(() => void goto(withTxState({ pathname: "/finance/transactions", search: "" }, { mode: "new" }))),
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
                await goto("/tasks/list");
                await tick();
                document.getElementById("task-search")?.focus();
            }),
        },
        ...[
            { path: "/today", label: "Today" },
            { path: "/tasks/board", label: "Tasks: board" },
            { path: "/tasks/list", label: "Tasks: list" },
            { path: "/tasks/gantt", label: "Tasks: Gantt" },
            { path: "/tasks/cards", label: "Tasks: Cards" },
            { path: "/tags", label: "Tags" },
            { path: "/calendar", label: "Calendar" },
            { path: "/finance/transactions", label: "Finance" },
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

    /** The rows split by group, keeping the order they came in. */
    const groups = $derived(
        rows.reduce<{ name: string; rows: Command[] }[]>((list, row) => {
            const last = list.at(-1);

            if (last?.name === row.group) {
                last.rows.push(row);
            } else {
                list.push({ name: row.group, rows: [row] });
            }

            return list;
        }, []),
    );
</script>

<!-- A click outside closes the palette, since nothing typed here is worth keeping. -->
<Dialog onclose={() => palette.close()} label="Command palette" width="min(100% - 2rem, 36rem)" height="min(28rem, 100% - 2rem)" top dismissOnOutside>
    <Cmd.Root shouldFilter={false} loop class="palette">
        <div class="search">
            <Search size={16} aria-hidden="true" />
            <Cmd.Input bind:value={query} placeholder="Type a command or search tasks" aria-label="Type a command or search tasks" />
            <kbd>Esc</kbd>
        </div>
        <Cmd.List class="palette-list">
            <Cmd.Viewport>
                {#each groups as group (group.name)}
                    <Cmd.Group>
                        <Cmd.GroupHeading class="palette-group">{group.name}</Cmd.GroupHeading>
                        <Cmd.GroupItems>
                            {#each group.rows as row (row.id)}
                                <Cmd.Item class="palette-row" value={row.id} onSelect={row.run}>{row.label}</Cmd.Item>
                            {/each}
                        </Cmd.GroupItems>
                    </Cmd.Group>
                {/each}
                <Cmd.Empty class="palette-none">Nothing matches "{query.trim()}".</Cmd.Empty>
            </Cmd.Viewport>
        </Cmd.List>
    </Cmd.Root>
</Dialog>

<style>
    :global(.palette) {
        display: flex;
        flex-direction: column;
        height: 100%;
    }

    .search {
        display: flex;
        flex: none;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-3) var(--space-4);
        border-bottom: 1px solid var(--border);
        color: var(--text-muted);
    }

    .search :global(input) {
        flex: 1;
        min-width: 0;
        border: 0;
        background: transparent;
        color: var(--text);
        font: inherit;
        outline: none;
    }

    kbd {
        padding: 0 var(--space-1);
        border: 1px solid var(--border);
        border-radius: 5px;
        font: inherit;
        font-size: var(--text-2xs);
    }

    :global(.palette-list) {
        flex: 1;
        min-height: 0;
        padding: var(--space-1);
        overflow-y: auto;
    }

    :global(.palette-group) {
        padding: var(--space-2) var(--space-2) var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    :global(.palette-row) {
        padding: var(--space-2) var(--space-2);
        overflow: hidden;
        border-radius: var(--radius);
        text-overflow: ellipsis;
        white-space: nowrap;
        cursor: pointer;
    }

    :global(.palette-row[data-selected]) {
        background: color-mix(in srgb, var(--accent) 14%, transparent);
    }

    :global(.palette-none) {
        padding: var(--space-4) var(--space-2);
        color: var(--text-muted);
    }
</style>
