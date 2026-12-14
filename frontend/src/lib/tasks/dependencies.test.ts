import { describe, expect, test } from "vitest";
import type { Dependency } from "../board/board.svelte";
import {
    dependencyInputFor,
    dependencyLinesOf,
    describeDependency,
} from "./dependencies";

const dependencies: Dependency[] = [
    {
        id: "d1",
        predecessorId: "a",
        successorId: "b",
        type: "finish_to_start",
        lagHours: 0,
    },
    {
        id: "d2",
        predecessorId: "b",
        successorId: "c",
        type: "start_to_start",
        lagHours: 4,
    },
];

describe("dependencyLinesOf", () => {
    test("lists what a task waits for before what it blocks", () => {
        const lines = dependencyLinesOf("b", dependencies);

        expect(lines.map((line) => [line.direction, line.otherTaskId])).toEqual(
            [
                ["waits-for", "a"],
                ["blocks", "c"],
            ],
        );
    });

    test("is empty for an unrelated task", () => {
        expect(dependencyLinesOf("z", dependencies)).toEqual([]);
    });
});

describe("describeDependency", () => {
    test("names the type and the lag", () => {
        expect(describeDependency(dependencies[0])).toBe("Finish to start");
        expect(describeDependency(dependencies[1])).toBe(
            "Start to start, lag 4 h",
        );
    });
});

describe("dependencyInputFor", () => {
    test("puts the task on the successor side when it waits", () => {
        expect(
            dependencyInputFor("b", "waits-for", "a", "finish_to_start", 2),
        ).toEqual({
            predecessorId: "a",
            successorId: "b",
            type: "finish_to_start",
            lagHours: 2,
        });
    });

    test("puts the task on the predecessor side when it blocks", () => {
        expect(
            dependencyInputFor("b", "blocks", "c", "finish_to_finish", 0),
        ).toEqual({
            predecessorId: "b",
            successorId: "c",
            type: "finish_to_finish",
            lagHours: 0,
        });
    });
});
