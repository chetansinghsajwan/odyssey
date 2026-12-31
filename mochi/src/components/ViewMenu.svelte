<script lang="ts" module>
    import type { Component } from "svelte";

    /** One view in the menu. The icon shows on the button while that view is open. */
    export type ViewMenuOption<T extends string> = {
        value: T;
        label: string;
        icon: Component<{ size?: number; "aria-hidden"?: "true" }>;
    };
</script>

<script lang="ts" generics="T extends string">
    import { DropdownMenu } from "bits-ui";
    import Check from "@lucide/svelte/icons/check";
    import Button from "./Button.svelte";

    let {
        options,
        value,
        onselect,
        round = false,
    }: {
        options: ViewMenuOption<T>[];
        value: T;
        onselect: (value: T) => void;
        /** Draws the button as a frosted circle, as on a phone's top bar. */
        round?: boolean;
    } = $props();

    const current = $derived(options.find((option) => option.value === value) ?? options[0]);
</script>

<!-- The phone's view switch: an icon button with the open view's icon, and a menu of the views. -->
<DropdownMenu.Root>
    <DropdownMenu.Trigger>
        {#snippet child({ props })}
            <Button {...props} {round} icon={current.icon} label="Change view, {current.label.toLowerCase()}" />
        {/snippet}
    </DropdownMenu.Trigger>
    <DropdownMenu.Portal>
        <DropdownMenu.Content class="menu" align="end" sideOffset={6} collisionPadding={8}>
            {#each options as option (option.value)}
                <DropdownMenu.Item class="menu-item" onSelect={() => onselect(option.value)}>
                    <span class="menu-mark">
                        {#if option.value === current.value}
                            <Check size={14} aria-hidden="true" />
                        {:else}
                            <option.icon size={14} aria-hidden="true" />
                        {/if}
                    </span>
                    {option.label}
                </DropdownMenu.Item>
            {/each}
        </DropdownMenu.Content>
    </DropdownMenu.Portal>
</DropdownMenu.Root>
