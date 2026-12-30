<script lang="ts">
    let { items }: { items: { name: string; color: string }[] } = $props();
</script>

<ul class="legend" aria-label="Legend">
    {#each items as item (item.name)}
        <li><i style:background={item.color}></i>{item.name}</li>
    {/each}
</ul>

<style>
    .legend {
        display: flex;
        flex-wrap: wrap;
        gap: var(--space-1) var(--space-3);
        margin: 0;
        padding: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
        list-style: none;
    }

    li {
        display: inline-flex;
        align-items: center;
        gap: var(--space-1);
    }

    i {
        display: inline-block;
        width: 10px;
        height: 10px;
        border-radius: 3px;
    }
</style>
