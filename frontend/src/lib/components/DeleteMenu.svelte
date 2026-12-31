<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import { DropdownMenu } from "bits-ui";
    import Ellipsis from "@lucide/svelte/icons/ellipsis";
    import Trash from "@lucide/svelte/icons/trash";

    let {
        label,
        ondelete,
    }: {
        /** What the menu's one item says, such as "Delete task". */
        label: string;
        ondelete: () => unknown;
    } = $props();
</script>

<!-- A dialog header's "More actions" menu: a round button whose menu offers deleting what is open. -->
<DropdownMenu.Root>
    <DropdownMenu.Trigger>
        {#snippet child({ props })}
            <Button {...props} round icon={Ellipsis} label="More actions" />
        {/snippet}
    </DropdownMenu.Trigger>
    <DropdownMenu.Portal>
        <DropdownMenu.Content class="menu" align="end" sideOffset={4} collisionPadding={8}>
            <DropdownMenu.Item class="menu-item danger" onSelect={ondelete}>
                <span class="menu-mark"><Trash size={14} aria-hidden="true" /></span>
                {label}
            </DropdownMenu.Item>
        </DropdownMenu.Content>
    </DropdownMenu.Portal>
</DropdownMenu.Root>
