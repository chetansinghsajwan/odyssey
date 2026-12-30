<script lang="ts">
    import type { TableData } from "#lib/finance/chart-tables.ts";

    let { data, caption }: { data: TableData; caption: string } = $props();
</script>

<div class="wrap">
    <table>
        <caption class="sr-only">{caption}</caption>
        <thead>
            <tr>
                {#each data.headers as header, index (index)}
                    <th scope="col" class:num={index > 0}>{header}</th>
                {/each}
            </tr>
        </thead>
        <tbody>
            {#each data.rows as row, rowIndex (rowIndex)}
                <tr>
                    {#each row as cell, index (index)}
                        {#if index === 0}
                            <th scope="row">{cell}</th>
                        {:else}
                            <td class="num">{cell}</td>
                        {/if}
                    {/each}
                </tr>
            {/each}
        </tbody>
    </table>

    {#if data.rows.length === 0}
        <p class="empty">No data for this period.</p>
    {/if}
</div>

<style>
    .wrap {
        max-height: 16rem;
        overflow: auto;
    }

    table {
        width: 100%;
        border-collapse: collapse;
        font-size: var(--text-sm);
    }

    th,
    td {
        padding: var(--space-1) var(--space-2);
        border-bottom: 1px solid var(--border);
        text-align: left;
        white-space: nowrap;
    }

    thead th {
        position: sticky;
        top: 0;
        background: var(--surface);
        color: var(--text-muted);
        font-size: var(--text-sm);
        font-weight: 600;
    }

    tbody th {
        font-weight: 500;
    }

    .num {
        font-variant-numeric: tabular-nums;
        text-align: right;
    }

    .empty {
        margin: var(--space-2) 0 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .sr-only {
        position: absolute;
        width: 1px;
        height: 1px;
        overflow: hidden;
        clip-path: inset(50%);
        white-space: nowrap;
    }
</style>
