/** The areas of the app the sidebar links to. A page outside them is "other". */
export type Section =
    | "today"
    | "tasks"
    | "tags"
    | "time"
    | "calendar"
    | "finance"
    | "projects"
    | "notes"
    | "habits"
    | "settings"
    | "other";

/** Returns the area a page belongs to: Tasks has three views and Finance every page under /finance. */
export function sectionOf(pathname: string): Section {
    if (pathname === "/tasks" || pathname.startsWith("/tasks/")) {
        return "tasks";
    }

    if (pathname === "/tags") {
        return "tags";
    }

    if (pathname === "/finance" || pathname.startsWith("/finance/")) {
        return "finance";
    }

    if (pathname === "/projects") {
        return "projects";
    }

    if (pathname === "/habits") {
        return "habits";
    }

    if (pathname === "/time") {
        return "time";
    }

    if (pathname === "/notes") {
        return "notes";
    }

    if (pathname === "/today") {
        return "today";
    }

    if (pathname === "/calendar") {
        return "calendar";
    }

    return pathname === "/settings" ? "settings" : "other";
}

/** The areas in a phone's bottom tabs, from left to right. */
export const tabSections: readonly Section[] = [
    "today",
    "tasks",
    "time",
    "finance",
];

/**
 * Returns the side the next area's tab sits on: 1 for right of the current one, -1 for left. It is 0
 * when either area has no tab, or they are the same.
 */
export function tabSide(from: Section, to: Section): -1 | 0 | 1 {
    const start = tabSections.indexOf(from);
    const end = tabSections.indexOf(to);
    if (start < 0 || end < 0) return 0;

    return Math.sign(end - start) as -1 | 0 | 1;
}
