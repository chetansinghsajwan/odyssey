import type { Project } from "./projects.svelte";

/** A project and how deep it sits: 0 for a top-level project. */
export type ProjectRow = { project: Project; depth: number };

/**
 * Returns the projects with each one right after its parent and indented by its depth, siblings in
 * the order they came. A project whose parent is not in the list is shown at the top level, so a
 * filtered list never loses a project.
 */
export function projectRows(projects: Project[]): ProjectRow[] {
    const ids = new Set(projects.map((project) => project.id));
    const childrenOf = new Map<string | undefined, Project[]>();

    for (const project of projects) {
        const key =
            project.parentId && ids.has(project.parentId)
                ? project.parentId
                : undefined;

        childrenOf.set(key, [...(childrenOf.get(key) ?? []), project]);
    }

    const rows: ProjectRow[] = [];
    const walk = (parentId: string | undefined, depth: number) => {
        for (const project of childrenOf.get(parentId) ?? []) {
            rows.push({ project, depth });
            walk(project.id, depth + 1);
        }
    };

    walk(undefined, 0);

    return rows;
}

/** Returns the name of a project with the names of the projects around it, such as "Odyssey / Web". */
export function projectPath(
    project: Project,
    byId: Map<string, Project>,
): string {
    const names = [project.name];
    const seen = new Set([project.id]);
    let parentId = project.parentId;

    while (parentId && !seen.has(parentId)) {
        const parent = byId.get(parentId);

        if (!parent) {
            break;
        }

        names.unshift(parent.name);
        seen.add(parent.id);
        parentId = parent.parentId;
    }

    return names.join(" / ");
}

/** Returns the IDs of the projects inside a project, at any depth. */
export function descendantProjectIds(
    projectId: string,
    projects: Project[],
): Set<string> {
    const found = new Set<string>();
    const pending = [projectId];

    while (pending.length > 0) {
        const current = pending.pop();

        for (const project of projects) {
            if (project.parentId === current && !found.has(project.id)) {
                found.add(project.id);
                pending.push(project.id);
            }
        }
    }

    return found;
}
