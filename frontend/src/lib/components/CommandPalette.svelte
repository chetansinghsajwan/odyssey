<script lang="ts">
    import { tick } from "svelte";
    import { goto } from "$app/navigation";
    import type { Command } from "@odyssey/mochi/palette/commands.ts";
    import { palette } from "#lib/palette/palette.svelte.ts";
    import { sidebar } from "#lib/layout/current.ts";
    import { withTxState } from "#lib/finance/tx-query.ts";
    import { board, session } from "#lib/session/current.ts";
    import { withPanel } from "#lib/tasks/route.ts";
    import Palette from "@odyssey/mochi/components/CommandPalette.svelte";

    /** The most task results the palette lists under the commands. */
    const maxTaskResults = 8;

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
            { path: "/finance/transactions", label: "Money" },
            { path: "/finance/charts", label: "Money: charts" },
            { path: "/finance/budgets", label: "Money: budgets" },
            { path: "/finance/manage", label: "Money: manage" },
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

    /** Returns the tasks whose title has the typed text, shown only once something is typed. */
    function matchingTasks(query: string): Command[] {
        const needle = query.trim().toLowerCase();

        if (needle === "") {
            return [];
        }

        return board.tasks
            .filter((task) => !board.isPending(task.id) && task.title.toLowerCase().includes(needle))
            .slice(0, maxTaskResults)
            .map((task) => ({
                id: `task-${task.id}`,
                group: "Tasks",
                label: task.title,
                run: run(() => void goto(`/${withPanel(new URLSearchParams(), { kind: "view", taskId: task.id })}`)),
            }));
    }
</script>

<Palette {commands} search={matchingTasks} placeholder="Type a command or search tasks" onclose={() => palette.close()} />
