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

/** A tag name after `#` starts with a letter, so "#12" and "C#" stay as text. */
const hashTagPattern = /(^|\s)#([\p{L}][\p{L}\p{N}_-]*)/gu;

/**
 * Splits the tags typed with `#` out of a task title: "Fix login #bug #urgent" is the title
 * "Fix login" and the tag names "bug" and "urgent". A title that would be empty without its tags
 * is kept as typed, so the task is never created with no title.
 */
export function splitTitleTags(text: string): {
    title: string;
    tagNames: string[];
} {
    const tagNames = [...text.matchAll(hashTagPattern)].map(
        (match) => match[2] as string,
    );
    const title = text
        .replace(hashTagPattern, "$1")
        .replace(/\s+/g, " ")
        .trim();

    if (tagNames.length === 0 || title === "") {
        return { title: text.trim(), tagNames: [] };
    }

    return { title, tagNames };
}

/** Returns the tags with the IDs, in the order of the IDs. An ID with no tag is left out. */
export function tagsByIds(tags: Tag[], ids: string[]): Tag[] {
    return ids.flatMap((id) => {
        const tag = tags.find((entry) => entry.id === id);

        return tag ? [tag] : [];
    });
}
