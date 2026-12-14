import { describe, expect, test } from "vitest";
import { findTagByName, suggestTags } from "./tags";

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
