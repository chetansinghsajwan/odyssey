import { describe, expect, test } from "vitest";
import { type Command, filterCommands } from "./commands";

/** Builds a command that does nothing. */
function make(id: string, label: string, keywords?: string): Command {
    return { id, label, keywords, group: "Create", run: () => {} };
}

const commands = [
    make("task", "Add a task", "new create"),
    make("tx", "Add a transaction", "money expense"),
    make("finance", "Go to Finance", "money"),
];

describe("filterCommands", () => {
    test("keeps every command for an empty query", () => {
        expect(filterCommands(commands, "  ")).toHaveLength(3);
    });

    test("matches words in any order, in the label or the keywords", () => {
        expect(filterCommands(commands, "task add").map((c) => c.id)).toEqual([
            "task",
        ]);
        expect(filterCommands(commands, "expense").map((c) => c.id)).toEqual([
            "tx",
        ]);
    });

    test("puts the labels that start with the text first", () => {
        expect(filterCommands(commands, "go").map((c) => c.id)).toEqual([
            "finance",
        ]);
        expect(filterCommands(commands, "money").map((c) => c.id)).toEqual([
            "tx",
            "finance",
        ]);
        expect(filterCommands(commands, "add").map((c) => c.id)).toEqual([
            "task",
            "tx",
        ]);
    });
});
