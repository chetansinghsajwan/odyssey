<ul class="legend">
    <li><i class="swatch" style:background="var(--accent)"></i>In progress</li>
    <li><i class="swatch" style:background="var(--text-muted)" style:opacity="0.6"></i>To do</li>
    <li><i class="swatch" style:background="var(--warning)"></i>In review</li>
    <li><i class="swatch" style:background="var(--success)"></i>Done</li>
    <li><i class="swatch weekend"></i>Weekend</li>
    <li class="note">
        Arrows join a task to the one it waits for. Drag a bar to change its start, drag its right edge to change
        the hours.
    </li>
</ul>

<style>
    .legend {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2) var(--space-4);
        margin: var(--space-2) 0 0;
        padding: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
        list-style: none;
    }

    .note {
        max-width: 60ch;
    }

    li {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
    }

    .swatch {
        display: inline-block;
        width: 18px;
        height: 8px;
        border-radius: 3px;
    }

    .weekend {
        border: 1px solid var(--border);
        background: color-mix(in srgb, var(--text) 8%, transparent);
    }
</style>
