import type { TaskInput } from "../board/board.svelte";
import type { Project } from "../projects/projects.svelte";

/** What the quick-add marks in a title need to know. */
export type QuickAddContext = {
    /** The projects a `+name` can name. */
    projects: Project[];

    /** The signed-in user's ID, which `@me` stands for, or undefined before it is known. */
    viewerId: string | undefined;
};

/** A `+project` or `@person` mark: it starts the title or follows a space, and a letter comes first. */
const markPattern = /(^|\s)([+@])([\p{L}][\p{L}\p{N}_-]*)/gu;

/** Reduces a project name or a typed mark to letters and digits, so "Helix Improved" matches +helix-improved. */
function key(text: string): string {
    return text.toLowerCase().replace(/[\s_-]+/g, "");
}

/**
 * Takes the marks out of a task title and turns them into fields: `+Odyssey` picks the project
 * and `@me` assigns the task to the user. A mark that names nothing known stays in the title, so
 * no typed text is lost. A title that would be empty without its marks is kept as typed.
 */
export function quickAddInput(
    input: TaskInput,
    context: QuickAddContext,
): TaskInput {
    let projectId: string | undefined;
    let assigneeId: string | undefined;

    const title = input.title
        .replace(
            markPattern,
            (whole, space: string, sign: string, word: string) => {
                if (sign === "+") {
                    const project = context.projects.find(
                        (candidate) => key(candidate.name) === key(word),
                    );

                    if (!project) {
                        return whole;
                    }

                    projectId ??= project.id;

                    return space;
                }

                if (key(word) !== "me" || !context.viewerId) {
                    return whole;
                }

                assigneeId ??= context.viewerId;

                return space;
            },
        )
        .replace(/\s+/g, " ")
        .trim();

    if (title === "" || (projectId === undefined && assigneeId === undefined)) {
        return input;
    }

    return {
        ...input,
        title,
        projectId: projectId ?? input.projectId,
        assigneeId: assigneeId ?? input.assigneeId,
    };
}
