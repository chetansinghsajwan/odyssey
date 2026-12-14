<script lang="ts">
    let {
        label,
        value,
        options,
        onchange,
    }: {
        label: string;
        value: string;
        options: { value: string; label: string }[];
        onchange: (value: string) => void;
    } = $props();
</script>

<label class="chip">
    <span>{label}</span>
    <select {value} onchange={(event) => onchange(event.currentTarget.value)}>
        {#each options as option (option.value)}
            <option value={option.value}>{option.label}</option>
        {/each}
    </select>
</label>

<style>
    .chip {
        display: inline-flex;
        align-items: center;
        gap: 0.375rem;
        padding: 0.25rem 0.5rem 0.25rem 0.75rem;
        border: 1px solid var(--border);
        border-radius: 999px;
        background: var(--surface);
        color: var(--text-muted);
        font-size: var(--text-xs);
    }

    select {
        max-width: 10rem;
        border: 0;
        background: transparent;
        color: var(--text);
        font-size: var(--text-xs);
        font-weight: 600;
    }
</style>
