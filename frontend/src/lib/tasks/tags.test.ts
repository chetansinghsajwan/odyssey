import { describe, expect, test } from "vitest";
import { findTagByName, splitTitleTags, suggestTags } from "./tags";

const tags = [
    { id: "1", name: "work" },
    { id: "2", name: "Finance" },
    { id: "3", name: "workshop" },
];

describe("findTagByName", () => {
    test("ignores case and surrounding spaces", () => {
        expect(findTagByName(tags, "  FINANCE ")?.id).toBe("2");
    });

    test("finds nothing for a new name", () => {
        expect(findTagByName(tags, "life")).toBeUndefined();
    });
});

describe("suggestTags", () => {
    test("lists unselected tags that contain the text", () => {
        expect(suggestTags(tags, ["1"], "wor").map((tag) => tag.id)).toEqual([
            "3",
        ]);
    });

    test("lists every unselected tag for empty text, up to the limit", () => {
        expect(suggestTags(tags, [], "")).toHaveLength(3);
        expect(
            suggestTags(
                Array.from({ length: 10 }, (_, i) => ({
                    id: `${i}`,
                    name: `t${i}`,
                })),
                [],
                "",
            ),
        ).toHaveLength(6);
    });
});

describe("splitTitleTags", () => {
    test("takes the tags out of the title", () => {
        expect(splitTitleTags("Fix login #bug #urgent")).toEqual({
            title: "Fix login",
            tagNames: ["bug", "urgent"],
        });
    });

    test("finds a tag in the middle of the title", () => {
        expect(splitTitleTags("Fix #bug in login")).toEqual({
            title: "Fix in login",
            tagNames: ["bug"],
        });
    });

    test("leaves a number or a hash inside a word as text", () => {
        expect(splitTitleTags("Close issue #12 for C#")).toEqual({
            title: "Close issue #12 for C#",
            tagNames: [],
        });
    });

    test("keeps the text when only tags were typed", () => {
        expect(splitTitleTags("#bug")).toEqual({ title: "#bug", tagNames: [] });
    });
});
