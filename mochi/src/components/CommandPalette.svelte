<script lang="ts">
    import Search from "@lucide/svelte/icons/search";
    import { Command as Cmd } from "bits-ui";
    import { type Command, filterCommands } from "../palette/commands.ts";
    import Dialog from "./Dialog.svelte";

    let {
        commands,
        search,
        placeholder = "Type a command",
        onclose,
    }: {
        commands: Command[];

        /** Extra rows for the typed text, such as matching records, listed after the commands. */
        search?: (query: string) => Command[];

        /** The hint in the search field, which is also its label. */
        placeholder?: string;
        onclose: () => void;
    } = $props();

    /** The text typed in the search field. */
    let query = $state("");

    const rows = $derived([...filterCommands(commands, query), ...(search?.(query) ?? [])]);

    /** The rows split by group, keeping the order they came in. */
    const groups = $derived(
        rows.reduce<{ name: string; rows: Command[] }[]>((list, row) => {
            const last = list.at(-1);

            if (last?.name === row.group) {
                last.rows.push(row);
            } else {
                list.push({ name: row.group, rows: [row] });
            }

            return list;
        }, []),
    );
</script>

<!-- A click outside closes the palette, since nothing typed here is worth keeping. -->
<Dialog {onclose} label="Command palette" width="min(100% - 2rem, 36rem)" height="min(28rem, 100% - 2rem)" top dismissOnOutside>
    <Cmd.Root shouldFilter={false} loop class="palette">
        <div class="search">
            <Search size={16} aria-hidden="true" />
            <Cmd.Input bind:value={query} {placeholder} aria-label={placeholder} />
            <kbd>Esc</kbd>
        </div>
        <Cmd.List class="palette-list">
            <Cmd.Viewport>
                {#each groups as group (group.name)}
                    <Cmd.Group>
                        <Cmd.GroupHeading class="palette-group">{group.name}</Cmd.GroupHeading>
                        <Cmd.GroupItems>
                            {#each group.rows as row (row.id)}
                                <Cmd.Item class="palette-row" value={row.id} onSelect={row.run}>{row.label}</Cmd.Item>
                            {/each}
                        </Cmd.GroupItems>
                    </Cmd.Group>
                {/each}
                <Cmd.Empty class="palette-none">Nothing matches "{query.trim()}".</Cmd.Empty>
            </Cmd.Viewport>
        </Cmd.List>
    </Cmd.Root>
</Dialog>

<style>
    :global(.palette) {
        display: flex;
        flex-direction: column;
        height: 100%;
    }

    .search {
        display: flex;
        flex: none;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-3) var(--space-4);
        border-bottom: 1px solid var(--border);
        color: var(--text-muted);
    }

    .search :global(input) {
        flex: 1;
        min-width: 0;
        border: 0;
        background: transparent;
        color: var(--text);
        font: inherit;
        outline: none;
    }

    kbd {
        padding: 0 var(--space-1);
        border: 1px solid var(--border);
        border-radius: 5px;
        font: inherit;
        font-size: var(--text-2xs);
    }

    :global(.palette-list) {
        flex: 1;
        min-height: 0;
        padding: var(--space-1);
        overflow-y: auto;
    }

    :global(.palette-group) {
        padding: var(--space-2) var(--space-2) var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    :global(.palette-row) {
        padding: var(--space-2) var(--space-2);
        overflow: hidden;
        border-radius: var(--radius);
        text-overflow: ellipsis;
        white-space: nowrap;
        cursor: pointer;
    }

    :global(.palette-row[data-selected]) {
        background: color-mix(in srgb, var(--accent) 14%, transparent);
    }

    :global(.palette-none) {
        padding: var(--space-4) var(--space-2);
        color: var(--text-muted);
    }
</style>
