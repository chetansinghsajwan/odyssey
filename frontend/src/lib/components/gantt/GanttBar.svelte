<script lang="ts">
    import type { BarBox } from "#lib/gantt/arrows.ts";
    import type { DragMode } from "#lib/gantt/drag.ts";
    import { snapDrag } from "#lib/gantt/drag.ts";
    import { rowHeight } from "#lib/gantt/rows.ts";
    import type { StatusTone } from "#lib/tasks/status.ts";
    import { toneColor } from "#lib/tasks/status.ts";
    import type { Task } from "#lib/board/board.svelte.ts";

    let {
        task,
        box,
        rowIndex,
        tone,
        completion,
        isParent,
        isMovable,
        dayWidth,
        label,
        onopen,
        oncommit,
    }: {
        task: Task;
        box: BarBox;
        rowIndex: number;
        tone: StatusTone;
        completion: number;
        isParent: boolean;
        isMovable: boolean;
        dayWidth: number;
        label: string;
        onopen: (task: Task) => void;
        oncommit: (task: Task, mode: DragMode, deltaDays: number) => Promise<void>;
    } = $props();

    /** How far the pointer must travel before a press counts as a drag and not a click. */
    const dragThreshold = 4;

    /** The drag in progress, or null. */
    let drag = $state<{ mode: DragMode; startX: number; deltaX: number } | null>(null);

    const color = $derived(toneColor(tone));
    const snappedDeltaX = $derived(
        drag ? snapDrag(drag.mode, drag.deltaX / dayWidth) * dayWidth : 0,
    );
    const left = $derived(box.left + (drag?.mode === "move" ? snappedDeltaX : 0));
    const width = $derived(
        Math.max(8, box.right - box.left + (drag?.mode === "resize" ? snappedDeltaX : 0)),
    );
    const height = $derived(isParent ? 10 : 16);
    const top = $derived(rowIndex * rowHeight + (rowHeight - height) / 2);

    /** Starts a drag of the bar or of its right edge. */
    function onpointerdown(event: PointerEvent, mode: DragMode) {
        if (event.button !== 0) {
            return;
        }

        if (mode === "resize") {
            event.stopPropagation();
        }

        (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
        drag = { mode, startX: event.clientX, deltaX: 0 };
    }

    /** Follows the pointer. */
    function onpointermove(event: PointerEvent) {
        event.stopPropagation();

        if (drag) {
            drag = { ...drag, deltaX: event.clientX - drag.startX };
        }
    }

    /** Ends the drag: a short press opens the task, a longer one saves the change. */
    async function onpointerup(event: PointerEvent) {
        // The handle sits inside the bar, so without this both would end the same drag.
        event.stopPropagation();

        if (!drag) {
            return;
        }

        const finished = drag;

        if (Math.abs(finished.deltaX) < dragThreshold) {
            drag = null;

            if (finished.mode === "move") {
                onopen(task);
            }

            return;
        }

        // The bar stays where it was dropped until the save answers, so it does not jump back.
        await oncommit(task, finished.mode, finished.deltaX / dayWidth);
        drag = null;
    }
</script>

<div
    class="bar"
    class:parent={isParent}
    class:movable={isMovable}
    class:dragging={drag !== null}
    data-tone={tone}
    style:left="{left}px"
    style:width="{width}px"
    style:top="{top}px"
    style:height="{height}px"
    style:--bar-color={color}
    title={label}
    role="presentation"
    onpointerdown={isMovable ? (event) => onpointerdown(event, "move") : () => onopen(task)}
    {onpointermove}
    {onpointerup}
    onpointercancel={() => (drag = null)}
>
    <i class="fill" style:transform="scaleX({completion})"></i>

    {#if isMovable}
        <span
            class="handle"
            role="presentation"
            onpointerdown={(event) => onpointerdown(event, "resize")}
            {onpointermove}
            {onpointerup}
            onpointercancel={() => (drag = null)}
        ></span>
    {/if}
</div>

<style>
    .bar {
        position: absolute;
        z-index: 2;
        border-radius: 5px;
        background: color-mix(in srgb, var(--bar-color) 28%, transparent);
        overflow: hidden;
        cursor: pointer;
        touch-action: pan-y;
        user-select: none;
    }

    .bar[data-tone="todo"] {
        background: color-mix(in srgb, var(--text-muted) 30%, transparent);
    }

    .bar.movable {
        cursor: grab;
    }

    .bar.dragging {
        cursor: grabbing;
        outline: 1px solid var(--bar-color);
    }

    .fill {
        display: block;
        width: 100%;
        height: 100%;
        background: var(--bar-color);
        transform-origin: left;
        transition: transform 200ms var(--ease);
    }

    .handle {
        position: absolute;
        top: 0;
        right: 0;
        bottom: 0;
        width: 7px;
        cursor: ew-resize;
        touch-action: none;
    }

    @media (hover: hover) {
        .handle:hover {
            background: color-mix(in srgb, var(--text) 25%, transparent);
        }
    }
</style>
