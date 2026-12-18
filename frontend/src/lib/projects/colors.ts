import type { Project } from "./projects.svelte";
import { projectPath } from "./tree";

/** The CSS color of a project's color number, such as `var(--c2)`. */
export function projectColor(colorIndex: number): string {
    return `var(--c${colorIndex})`;
}

/** The color number a new project starts with. */
export const defaultProjectColor = 1;

/** How a project dropdown is built. */
export type ProjectOptionsConfig = {
    /** The label of the first choice. It defaults to "No project". */
    noneLabel?: string;

    /** A project that stays in the list even when archived, such as the one a task already has. */
    keep?: string;

    /** List archived projects too, as a filter does. */
    all?: boolean;
};

/**
 * Builds the choices of a project dropdown: the "none" choice first, then the active projects with
 * their colors. Archived projects are left out, except the one in `keep`, or all of them for a
 * filter.
 */
export function projectOptions(
    projects: Project[],
    {
        noneLabel = "No project",
        keep = "",
        all = false,
    }: ProjectOptionsConfig = {},
): { value: string; label: string; color?: number }[] {
    const byId = new Map(projects.map((project) => [project.id, project]));

    return [
        { value: "", label: noneLabel },
        ...projects
            .filter(
                (project) =>
                    all || project.status === "active" || project.id === keep,
            )
            .map((project) => ({
                value: project.id,
                label:
                    project.status === "archived"
                        ? `${projectPath(project, byId)} (archived)`
                        : projectPath(project, byId),
                color: project.colorIndex,
            })),
    ];
}
