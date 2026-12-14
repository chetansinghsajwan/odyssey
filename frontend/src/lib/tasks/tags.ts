import type { Tag } from "../board/board.svelte";

/** The most suggestions the tag field lists at once. */
export const maxTagSuggestions = 6;

/** Finds a tag by its name, ignoring case and spaces at the ends. */
export function findTagByName(tags: Tag[], name: string): Tag | undefined {
    const wanted = name.trim().toLowerCase();

    return tags.find((tag) => tag.name.trim().toLowerCase() === wanted);
}

/** Returns the tags that are not selected and match the typed text, for the suggestion list. */
export function suggestTags(
    tags: Tag[],
    selectedIds: string[],
    typed: string,
): Tag[] {
    const needle = typed.trim().toLowerCase();

    return tags
        .filter(
            (tag) =>
                !selectedIds.includes(tag.id) &&
                tag.name.toLowerCase().includes(needle),
        )
        .slice(0, maxTagSuggestions);
}
