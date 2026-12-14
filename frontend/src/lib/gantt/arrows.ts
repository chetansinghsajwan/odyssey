import type { DependencyType } from "../board/board.svelte";

/** A point on the chart in pixels. */
export type Point = { x: number; y: number };

/** The place a bar takes on the chart, which arrows attach to. */
export type BarBox = {
    /** The left edge in pixels. */
    left: number;

    /** The right edge in pixels. */
    right: number;

    /** The vertical middle of the bar's row in pixels. */
    centerY: number;
};

/** How far an arrow runs straight out of a bar before it turns, in pixels. */
const stubLength = 10;

/** The rounding of the elbows in pixels. */
const cornerRadius = 4;

/**
 * Which edge of each bar a dependency type joins. The direction is the way the line travels
 * along the edge: out of a right edge goes right (+1), out of a left edge goes left (-1), and
 * into a left edge arrives going right (+1), into a right edge arrives going left (-1).
 */
const joins: Record<
    DependencyType,
    {
        fromEdge: "left" | "right";
        toEdge: "left" | "right";
        leaves: 1 | -1;
        arrives: 1 | -1;
    }
> = {
    finish_to_start: {
        fromEdge: "right",
        toEdge: "left",
        leaves: 1,
        arrives: 1,
    },
    start_to_start: {
        fromEdge: "left",
        toEdge: "left",
        leaves: -1,
        arrives: 1,
    },
    finish_to_finish: {
        fromEdge: "right",
        toEdge: "right",
        leaves: 1,
        arrives: -1,
    },
    start_to_finish: {
        fromEdge: "left",
        toEdge: "right",
        leaves: -1,
        arrives: -1,
    },
};

/**
 * Routes an arrow from the predecessor's bar to the successor's bar with right-angle elbows.
 * It leaves the predecessor's edge straight, turns once on a vertical run, and arrives at the
 * successor's edge straight, so the arrowhead points into the bar. When the bars are too close
 * for one vertical run, it detours through the gap between the two rows instead.
 */
export function routeArrow(
    type: DependencyType,
    from: BarBox,
    to: BarBox,
    rowHeight: number,
): Point[] {
    const join = joins[type];
    const x1 = join.fromEdge === "right" ? from.right : from.left;
    const x2 = join.toEdge === "right" ? to.right : to.left;
    const y1 = from.centerY;
    const y2 = to.centerY;
    const start: Point = { x: x1, y: y1 };
    const end: Point = { x: x2, y: y2 };

    const leaves = join.leaves;
    const arrives = join.arrives;

    // The turn must be at least a stub out of the first edge, and a stub before the second.
    const outX = x1 + leaves * stubLength;
    const inX = x2 - arrives * stubLength;

    if (leaves !== arrives) {
        const turnX =
            leaves === 1
                ? Math.max(x1, x2) + stubLength
                : Math.min(x1, x2) - stubLength;

        return [start, { x: turnX, y: y1 }, { x: turnX, y: y2 }, end];
    }

    const hasRoom = (inX - outX) * leaves >= 0;

    if (hasRoom) {
        const turnX = (x1 + x2) / 2;

        return [start, { x: turnX, y: y1 }, { x: turnX, y: y2 }, end];
    }

    const gapY = y1 + (y2 >= y1 ? 1 : -1) * (rowHeight / 2);

    return [
        start,
        { x: outX, y: y1 },
        { x: outX, y: gapY },
        { x: inX, y: gapY },
        { x: inX, y: y2 },
        end,
    ];
}

/** Turns the points of a route into an SVG path with softly rounded elbows. */
export function pathOf(points: Point[]): string {
    if (points.length === 0) {
        return "";
    }

    let path = `M${points[0].x} ${points[0].y}`;

    for (let index = 1; index < points.length - 1; index++) {
        const before = points[index - 1];
        const corner = points[index];
        const after = points[index + 1];

        const inLength = Math.hypot(corner.x - before.x, corner.y - before.y);
        const outLength = Math.hypot(after.x - corner.x, after.y - corner.y);
        const radius = Math.min(cornerRadius, inLength / 2, outLength / 2);

        if (radius === 0) {
            path += ` L${corner.x} ${corner.y}`;
            continue;
        }

        const enter = {
            x: corner.x - ((corner.x - before.x) / inLength) * radius,
            y: corner.y - ((corner.y - before.y) / inLength) * radius,
        };
        const leave = {
            x: corner.x + ((after.x - corner.x) / outLength) * radius,
            y: corner.y + ((after.y - corner.y) / outLength) * radius,
        };

        path += ` L${enter.x} ${enter.y} Q${corner.x} ${corner.y} ${leave.x} ${leave.y}`;
    }

    const last = points[points.length - 1];

    return `${path} L${last.x} ${last.y}`;
}
