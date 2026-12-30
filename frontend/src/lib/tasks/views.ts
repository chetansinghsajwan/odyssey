import ChartGantt from "@lucide/svelte/icons/chart-gantt";
import List from "@lucide/svelte/icons/list";
import Rows2 from "@lucide/svelte/icons/rows-2";
import SquareKanban from "@lucide/svelte/icons/square-kanban";

/** The views of the tasks, as the pages they open. They share the panel, so a switch keeps the open task. */
export const taskViews = [
    { value: "/tasks/board", label: "Board", icon: SquareKanban },
    { value: "/tasks/list", label: "List", icon: List },
    { value: "/tasks/gantt", label: "Gantt", icon: ChartGantt },
    { value: "/tasks/cards", label: "Cards", icon: Rows2 },
];
