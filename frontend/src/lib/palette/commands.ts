/** One thing the command palette can do. */
export type Command = {
    /** A stable name for the command, used as the list key. */
    id: string;

    /** What the command is called, such as "Add a task". */
    label: string;

    /** Extra words the search also matches, such as "new create". */
    keywords?: string;

    /** The section of the list the command sits in. */
    group: "Create" | "Go to" | "App" | "Tasks";

    /** Runs the command. */
    run: () => void;
};

/** Reports whether every word of the query appears in the text, in any order. */
function matchesWords(text: string, query: string): boolean {
    const haystack = text.toLowerCase();

    return query
        .toLowerCase()
        .split(/\s+/)
        .filter((word) => word !== "")
        .every((word) => haystack.includes(word));
}

/**
 * Returns the commands that match the typed text, those whose label starts with it first. An empty
 * query keeps every command in its order.
 */
export function filterCommands(commands: Command[], query: string): Command[] {
    const matching = commands.filter((command) =>
        matchesWords(`${command.label} ${command.keywords ?? ""}`, query),
    );
    const needle = query.trim().toLowerCase();

    if (needle === "") {
        return matching;
    }

    const startsWith = (command: Command) =>
        command.label.toLowerCase().startsWith(needle) ? 0 : 1;

    return [...matching].sort((a, b) => startsWith(a) - startsWith(b));
}
