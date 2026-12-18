import type { TaskInput } from "../board/board.svelte";
import { projects } from "../projects/current";
import { session } from "../session/current";
import { quickAddInput } from "./quick-add";

/** Applies the quick-add marks of a title, such as `+Odyssey` and `@me`, using the app's projects and user. */
export function quickAdd(input: TaskInput): TaskInput {
    return quickAddInput(input, {
        projects: projects.items,
        viewerId: session.user?.id,
    });
}
