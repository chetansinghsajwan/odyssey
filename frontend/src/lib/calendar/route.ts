import { type IsoDate, isIsoDate } from "@odyssey/mochi/dates.ts";
import type { Scale } from "./range";

/** Which of the two ways of reading the page is open: the calendar grid or the agenda list. */
export type CalendarView = "calendar" | "timeline";

/** The layers the page shows. Each can be switched off. */
export type Layers = { tasks: boolean; transactions: boolean };

/**
 * What the calendar page is showing. It lives in the URL query next to the task and
 * transaction dialog parameters, so a reload and a shared link keep it:
 * - `view=timeline` is the agenda. The calendar is the default and leaves no parameter.
 * - `scale=week` or `scale=day`. The month is the default.
 * - `date=2026-12-14` is the day the period is around. Today is the default.
 * - `layers=tasks`, `layers=transactions` or `layers=none`. Both on is the default.
 */
export type CalendarRoute = {
    view: CalendarView;
    scale: Scale;
    date: IsoDate;
    layers: Layers;
};

/** The read side of a URL query, which both `URLSearchParams` and SvelteKit's read-only copy have. */
export type QueryParams = {
    get(name: string): string | null;
    toString(): string;
};

/** The parameters this module owns. Every other parameter is left as it is. */
const ownedParams = ["view", "scale", "date", "layers"];

/** Reads the calendar state out of a URL's query. Anything unreadable falls back to the default. */
export function parseRoute(params: QueryParams, today: IsoDate): CalendarRoute {
    const scale = params.get("scale");
    const date = params.get("date");
    const layers = params.get("layers");

    return {
        view: params.get("view") === "timeline" ? "timeline" : "calendar",
        scale: scale === "week" || scale === "day" ? scale : "month",
        date: date !== null && isIsoDate(date) ? date : today,
        layers: {
            tasks: layers !== "transactions" && layers !== "none",
            transactions: layers !== "tasks" && layers !== "none",
        },
    };
}

/** Returns a query value for the layers, or null when both are on, which is the default. */
function layersParam(layers: Layers): string | null {
    if (layers.tasks && layers.transactions) {
        return null;
    }

    if (layers.tasks) {
        return "tasks";
    }

    return layers.transactions ? "transactions" : "none";
}

/**
 * Returns a query string, with its leading `?` or empty, that holds the calendar state and keeps
 * every other parameter of the current query. A value that is the default leaves no parameter.
 */
export function withRoute(
    current: QueryParams,
    route: CalendarRoute,
    today: IsoDate,
): string {
    const params = new URLSearchParams(current.toString());

    for (const name of ownedParams) {
        params.delete(name);
    }

    if (route.view === "timeline") {
        params.set("view", "timeline");
    }

    if (route.scale !== "month") {
        params.set("scale", route.scale);
    }

    if (route.date !== today) {
        params.set("date", route.date);
    }

    const layers = layersParam(route.layers);
    if (layers !== null) {
        params.set("layers", layers);
    }

    // A bare flag, such as the task panel's `edit`, reads better as `edit` than as `edit=`.
    const text = params.toString().replace(/=(&|$)/g, "$1");

    return text === "" ? "" : `?${text}`;
}

/** Returns the route that shows one day in the day view, as "+N more" and a day number do. */
export function dayRoute(route: CalendarRoute, date: IsoDate): CalendarRoute {
    return { ...route, view: "calendar", scale: "day", date };
}

/** Returns the route moved to the day that is today's. Today is the default, so it leaves no date. */
export function todayRoute(
    route: CalendarRoute,
    today: IsoDate,
): CalendarRoute {
    return { ...route, date: today };
}

/** Returns the route with one layer switched. */
export function withLayer(
    route: CalendarRoute,
    layer: keyof Layers,
    isOn: boolean,
): CalendarRoute {
    return { ...route, layers: { ...route.layers, [layer]: isOn } };
}
