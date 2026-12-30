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
