import Copy from "@lucide/svelte/icons/copy";
import Eye from "@lucide/svelte/icons/eye";
import Link from "@lucide/svelte/icons/link";
import Pencil from "@lucide/svelte/icons/pencil";
import Trash from "@lucide/svelte/icons/trash";
import type { MenuItem } from "@odyssey/mochi/context-menu/items.ts";
import type { Task } from "#lib/board/board.svelte.ts";
import { copyText } from "#lib/context-menu/clipboard.ts";
import { board } from "#lib/session/current.ts";
import { confirmDeleteTask } from "./delete";
import { editTask, openTask } from "./navigate";
import { withPanel } from "./route";
import { orderedStatuses } from "./status";

/** Returns the link that opens a task in the app. */
function taskLink(taskId: string): string {
    const query = withPanel(new URLSearchParams(), { kind: "view", taskId });

    return `${window.location.origin}/${query}`;
}

/**
 * Builds the right-click menu of a task: open and edit it, move it to a status, tick its tags,
 * copy its title or link, and delete it. The statuses and tags are toggles, so the menu shows what
 * the task has now.
 */
export function taskMenu(task: Task): MenuItem[] {
    const statuses: MenuItem[] = orderedStatuses(board.statuses).map(
        (status) => ({
            type: "item",
            label: status.name,
            checked: status.id === task.statusId,
            onselect: async () => {
                await board.moveTask(task, status.id);
            },
        }),
    );

    const tags: MenuItem[] =
        board.tags.length === 0
            ? [
                  {
                      type: "item",
                      label: "No tags yet",
                      disabled: true,
                      onselect: () => undefined,
                  },
              ]
            : board.tags.map((tag) => {
                  const has = task.tagIds.includes(tag.id);

                  return {
                      type: "item",
                      label: tag.name,
                      checked: has,
                      onselect: async () => {
                          await board.bulkUpdateTasks(
                              [task.id],
                              has
                                  ? { removeTagIds: [tag.id] }
                                  : { addTagIds: [tag.id] },
                          );
                      },
                  };
              });

    return [
        {
            type: "item",
            label: "Open",
            icon: Eye,
            onselect: () => openTask(task.id),
        },
        {
            type: "item",
            label: "Edit",
            icon: Pencil,
            onselect: () => editTask(task.id),
        },
        { type: "separator" },
        { type: "heading", label: "Status" },
        ...statuses,
        { type: "separator" },
        { type: "heading", label: "Tags" },
        ...tags,
        { type: "separator" },
        {
            type: "item",
            label: "Copy title",
            icon: Copy,
            onselect: async () => {
                await copyText(task.title);
            },
        },
        {
            type: "item",
            label: "Copy link",
            icon: Link,
            onselect: async () => {
                await copyText(taskLink(task.id));
            },
        },
        { type: "separator" },
        {
            type: "item",
            label: "Delete",
            icon: Trash,
            danger: true,
            onselect: async () => {
                await confirmDeleteTask(task);
            },
        },
    ];
}
