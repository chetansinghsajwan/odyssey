<script lang="ts">
    let {
        label,
        valueText,
        pressed = $bindable(),
    }: { label: string; valueText: string; pressed: boolean } = $props();
</script>

<button class="chip" class:active={pressed} type="button" aria-pressed={pressed} onclick={() => (pressed = !pressed)}>
    <span>{label}</span>
    <b>{valueText}</b>
</button>

<style>
    .chip {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
        padding: var(--space-1) var(--space-2);
        border: 1px solid var(--border);
        border-radius: 999px;
        background: var(--surface);
        color: var(--text-muted);
        font-size: var(--text-sm);
        cursor: pointer;
    }

    .chip.active {
        border-color: var(--accent);
        color: var(--accent);
    }

    b {
        color: var(--text);
        font-weight: 600;
    }

    @media (pointer: coarse) {
        .chip {
            min-height: 2.75rem;
        }
    }
</style>
