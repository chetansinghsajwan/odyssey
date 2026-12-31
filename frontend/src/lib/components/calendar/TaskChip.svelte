<script lang="ts">
    import { onDestroy } from "svelte";
    import { useActions } from "#lib/calendar/actions.ts";
    import { chipDrag } from "#lib/calendar/drag.svelte.ts";
    import { type DropElement, dropTargetAt } from "#lib/calendar/drop.ts";
    import { describeItem, formatTaskTime } from "#lib/calendar/format.ts";
    import { type TaskItem, isTimed, spanPosition } from "#lib/calendar/items.ts";
    import { type PlacedBlock, minuteAtOffset, offsetOfMinute } from "#lib/calendar/layout.ts";
    import { moveFromDrop, moveFromKey } from "#lib/calendar/reschedule.ts";
    import { formatMinute } from "#lib/calendar/time.ts";
    import type { IsoDate } from "@odyssey/mochi/dates.ts";
    import { arrive } from "@odyssey/mochi/motion.ts";
    import { toneColor } from "#lib/tasks/status.ts";

    let {
        item,
        date,
        placed,
    }: {
        item: TaskItem;

        /** The day this chip is on. A task that spans days has a chip on each. */
        date: IsoDate;

        /** Where the chip sits in a time column. Without it the chip is a line in a day. */
        placed?: PlacedBlock;
    } = $props();

    /** How far the pointer must travel before a press counts as a drag and not a click. */
    const dragThreshold = 4;

    const actions = useActions();

    let button = $state<HTMLButtonElement>();
    let press = $state<{
        pointerId: number;
        startX: number;
        startY: number;
        grabbedMinutes: number;
        rect: { left: number; top: number; width: number; height: number };
    } | null>(null);
    let drag = $state<{ dx: number; dy: number } | null>(null);

    /** Set when a drag ends, so the click that follows the release does not open the task. */
    let skipClick = false;

    const isBlock = $derived(placed !== undefined);
    const isTimedChip = $derived(isTimed(item));
    const marker = $derived(spanPosition(item, date));
    const color = $derived(toneColor(item.tone));
    const hint = "Drag it, or press Alt with an arrow key, to reschedule.";
    const label = $derived(`${describeItem(item, date)}. ${hint}`);
    const startText = $derived(
        item.startMinute !== null && marker === "single" ? formatMinute(item.startMinute) : "",
    );

    // While a chip is dragged, Escape drops the drag without moving anything.
    $effect(() => {
        if (!drag) {
            return;
        }

        const onkeydown = (event: KeyboardEvent) => {
            if (event.key === "Escape") {
                event.preventDefault();
                event.stopPropagation();
                finish();
                skipClick = true;
            }
        };

        window.addEventListener("keydown", onkeydown, true);

        return () => window.removeEventListener("keydown", onkeydown, true);
    });

    onDestroy(() => {
        if (chipDrag.key === item.key) {
            chipDrag.end();
        }
    });

    /** Clears the press and the drag. */
    function finish() {
        press = null;
        drag = null;

        if (chipDrag.key === item.key) {
            chipDrag.end();
        }
    }

    /** Starts a press. Touch is left to scrolling and tapping, so only a mouse or a pen drags. */
    function onpointerdown(event: PointerEvent) {
        if (event.button !== 0 || event.pointerType === "touch" || !button) {
            return;
        }

        const rect = button.getBoundingClientRect();

        button.setPointerCapture(event.pointerId);
        press = {
            pointerId: event.pointerId,
            startX: event.clientX,
            startY: event.clientY,
            grabbedMinutes: isBlock ? minuteAtOffset(event.clientY - rect.top) : 0,
            rect: {
                left: rect.left,
                top: rect.top,
                width: rect.width,
                height: rect.height,
            },
        };
    }

    /** Follows the pointer once it has moved past the threshold, and finds the day under it. */
    function onpointermove(event: PointerEvent) {
        if (!press || event.pointerId !== press.pointerId) {
            return;
        }

        const dx = event.clientX - press.startX;
        const dy = event.clientY - press.startY;

        if (!drag && Math.hypot(dx, dy) < dragThreshold) {
            return;
        }

        if (!drag) {
            chipDrag.begin(item.key);
        }

        drag = { dx, dy };
        chipDrag.target = dropTargetAt(
            document.elementsFromPoint(event.clientX, event.clientY) as unknown as DropElement[],
            event.clientY,
            press.grabbedMinutes,
        );
    }

    /** Ends the press: a drag over a day moves the task, a short press is left to the click. */
    function onpointerup(event: PointerEvent) {
        if (!press || event.pointerId !== press.pointerId) {
            return;
        }

        const wasDrag = drag !== null;
        const target = chipDrag.target;

        finish();

        if (!wasDrag) {
            return;
        }

        skipClick = true;
        setTimeout(() => (skipClick = false), 0);

        const move = target ? moveFromDrop(item.task, date, target, isTimedChip) : null;

        if (move) {
            void actions.moveTask(item.task, move, item.key);
        }
    }

    /** Opens the task, unless the click is the end of a drag. */
    function onclick() {
        if (skipClick) {
            skipClick = false;

            return;
        }

        actions.openTask(item.task.id);
    }

    /** Alt and an arrow key move the task by a day or a week, or half an hour in the time grid. */
    function onkeydown(event: KeyboardEvent) {
        if (!event.altKey || event.ctrlKey || event.metaKey) {
            return;
        }

        const move = moveFromKey(event.key, isBlock && isTimedChip);

        if (move) {
            event.preventDefault();

            // Holding the key down would send a save for every repeat.
            if (!event.repeat) {
                void actions.moveTask(item.task, move, item.key);
            }
        }
    }
</script>

<div
    class="slot"
    class:block={isBlock}
    style:top={placed ? `${offsetOfMinute(placed.top)}px` : undefined}
    style:height={placed
        ? `${offsetOfMinute(placed.height)}px`
        : drag && press
          ? `${press.rect.height}px`
          : undefined}
    style:left={placed ? `calc(${placed.column / placed.columns} * 100%)` : undefined}
    style:width={placed ? `${100 / placed.columns}%` : undefined}
    in:arrive
>
    <button
        bind:this={button}
        class="chip {marker}"
        class:block={isBlock}
        class:dragging={drag !== null}
        class:done={item.tone === "done"}
        type="button"
        style:--chip-color={color}
        style:position={drag ? "fixed" : undefined}
        style:left={drag && press ? `${press.rect.left + drag.dx}px` : undefined}
        style:top={drag && press ? `${press.rect.top + drag.dy}px` : undefined}
        style:width={drag && press ? `${press.rect.width}px` : undefined}
        style:height={drag && press && isBlock ? `${press.rect.height}px` : undefined}
        data-chip={item.key}
        title={label}
        aria-label={label}
        aria-keyshortcuts="Alt+ArrowLeft Alt+ArrowRight Alt+ArrowUp Alt+ArrowDown"
        {onpointerdown}
        {onpointermove}
        {onpointerup}
        onpointercancel={finish}
        {onclick}
        {onkeydown}
    >
        {#if isBlock}
            <span class="title">{item.title}</span>
            {#if placed && placed.height >= 45}
                <span class="range">{formatTaskTime(item)}</span>
            {/if}
        {:else}
            <span class="title">
                {#if startText}<span class="time">{startText}</span>{/if}
                {item.title}
            </span>
        {/if}
    </button>
</div>

<style>
    .slot {
        min-width: 0;
    }

    .slot.block {
        position: absolute;
        padding: 0 1px 1px;
    }

    .chip {
        display: flex;
        width: 100%;
        min-width: 0;
        align-items: baseline;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-1);
        border: 0;
        border-left: 3px solid var(--chip-color);
        border-radius: 5px;
        background: color-mix(in srgb, var(--chip-color) 18%, var(--surface));
        color: var(--text);
        font-size: var(--text-sm);
        line-height: 1.3;
        text-align: left;
        cursor: grab;
        user-select: none;
    }

    @media (hover: hover) {
        .chip:hover {
            background: color-mix(in srgb, var(--chip-color) 28%, var(--surface));
        }
    }

    .chip.done {
        color: var(--text-muted);
    }

    /* A task that spans days: the flat edge shows it goes on, and the chip reaches the cell edge. */
    .chip.start {
        margin-right: calc(-1 * var(--cell-pad, 0px));
        border-top-right-radius: 0;
        border-bottom-right-radius: 0;
    }

    .chip.middle {
        margin-right: calc(-1 * var(--cell-pad, 0px));
        margin-left: calc(-1 * var(--cell-pad, 0px));
        width: calc(100% + 2 * var(--cell-pad, 0px));
        border-left-width: 0;
        border-radius: 0;
    }

    .chip.end {
        margin-left: calc(-1 * var(--cell-pad, 0px));
        width: calc(100% + var(--cell-pad, 0px));
        border-left-width: 0;
        border-top-left-radius: 0;
        border-bottom-left-radius: 0;
    }

    .chip.block {
        flex-direction: column;
        gap: 0;
        height: 100%;
        overflow: hidden;
    }

    .title {
        min-width: 0;
        overflow: hidden;
        font-weight: 600;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .time {
        margin-right: var(--space-1);
        color: var(--text-muted);
        font-weight: 400;
        font-variant-numeric: tabular-nums;
    }

    .range {
        color: var(--text-muted);
        font-size: var(--text-2xs);
        font-variant-numeric: tabular-nums;
    }

    /* The dragged chip follows the pointer with no easing. */
    .chip.dragging {
        z-index: 50;
        border: 1px solid var(--chip-color);
        border-left-width: 3px;
        border-radius: 5px;
        background: color-mix(in srgb, var(--chip-color) 28%, var(--surface));
        cursor: grabbing;
        margin: 0;
    }

    @media (pointer: coarse) {
        .chip {
            cursor: pointer;
        }
    }
</style>
