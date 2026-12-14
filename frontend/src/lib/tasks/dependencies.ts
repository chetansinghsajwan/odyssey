import type {
    Dependency,
    DependencyInput,
    DependencyType,
} from "../board/board.svelte";

/** The four dependency types with the names the forms show. */
export const dependencyTypes: { value: DependencyType; label: string }[] = [
    { value: "finish_to_start", label: "Finish to start" },
    { value: "start_to_start", label: "Start to start" },
    { value: "finish_to_finish", label: "Finish to finish" },
    { value: "start_to_finish", label: "Start to finish" },
];

/** Which way a dependency points as seen from one task: it waits for the other, or blocks it. */
export type DependencyDirection = "waits-for" | "blocks";

/** One dependency as seen from one task. */
export type DependencyLine = {
    /** The dependency itself. */
    dependency: Dependency;

    /** Whether the task waits for the other one, or blocks it. */
    direction: DependencyDirection;

    /** The ID of the task on the other end. */
    otherTaskId: string;
};

/** Returns the name of a dependency type, such as "Finish to start". */
export function dependencyTypeLabel(type: DependencyType): string {
    return dependencyTypes.find((entry) => entry.value === type)?.label ?? type;
}

/** Describes a lag for a line: an empty string for none, else "lag 4 h". */
export function describeLag(lagHours: number): string {
    return lagHours === 0 ? "" : `lag ${lagHours} h`;
}

/** Describes the type and lag of a dependency, such as "Finish to start, lag 4 h". */
export function describeDependency(dependency: Dependency): string {
    const lag = describeLag(dependency.lagHours);

    return lag === ""
        ? dependencyTypeLabel(dependency.type)
        : `${dependencyTypeLabel(dependency.type)}, ${lag}`;
}

/** Returns the dependencies that touch a task: the ones it waits for first, then the ones it blocks. */
export function dependencyLinesOf(
    taskId: string,
    dependencies: Dependency[],
): DependencyLine[] {
    const waits = dependencies
        .filter((dependency) => dependency.successorId === taskId)
        .map((dependency) => ({
            dependency,
            direction: "waits-for" as const,
            otherTaskId: dependency.predecessorId,
        }));

    const blocks = dependencies
        .filter((dependency) => dependency.predecessorId === taskId)
        .map((dependency) => ({
            dependency,
            direction: "blocks" as const,
            otherTaskId: dependency.successorId,
        }));

    return [...waits, ...blocks];
}

/** Builds the request that ties a task to another, in either direction. */
export function dependencyInputFor(
    taskId: string,
    direction: DependencyDirection,
    otherTaskId: string,
    type: DependencyType,
    lagHours: number,
): DependencyInput {
    return direction === "waits-for"
        ? {
              predecessorId: otherTaskId,
              successorId: taskId,
              type,
              lagHours,
          }
        : {
              predecessorId: taskId,
              successorId: otherTaskId,
              type,
              lagHours,
          };
}
