<script lang="ts" generics="T extends string">
    let {
        options,
        value,
        label,
        tone = "solid",
        onchange,
    }: {
        options: { value: T; label: string }[];
        value: T;
        label: string;
        tone?: "solid" | "soft";
        onchange: (value: T) => void;
    } = $props();
</script>

<div class="seg {tone}" role="group" aria-label={label}>
    {#each options as option (option.value)}
        <button
            type="button"
            class:on={option.value === value}
            aria-pressed={option.value === value}
            onclick={() => onchange(option.value)}
        >
            {option.label}
        </button>
    {/each}
</div>

<style>
    .seg {
        display: flex;
        gap: 2px;
        padding: 2px;
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--bg);
    }

    button {
        flex: 1;
        padding: 0.3rem 0.75rem;
        border: 0;
        border-radius: 6px;
        background: transparent;
        color: var(--text-muted);
        font-size: var(--text-sm);
        white-space: nowrap;
        cursor: pointer;
    }

    button:hover:not(.on) {
        color: var(--text);
    }

    .solid button.on {
        background: var(--accent);
        color: var(--accent-text);
        font-weight: 600;
    }

    .soft button.on {
        background: color-mix(in srgb, var(--accent) 16%, transparent);
        color: var(--accent);
        font-weight: 600;
    }
</style>
