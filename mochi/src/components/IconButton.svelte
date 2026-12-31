<script lang="ts">
    import { Tooltip } from "bits-ui";
    import type { Component } from "svelte";

    let {
        icon: Icon,
        label,
        hint,
        kind = "quiet",
        type = "button",
        disabled = false,
        form,
        onclick,
    }: {
        icon: Component<{ size?: number; "aria-hidden"?: "true" }>;

        /** What the button does, in words. Screen readers announce it and the tooltip shows it. */
        label: string;

        /** A shortcut added to the tooltip, such as "Ctrl+Enter". */
        hint?: string;

        /** A primary button confirms, a danger button deletes, a quiet one does the rest. */
        kind?: "primary" | "danger" | "quiet";
        type?: "button" | "submit";
        disabled?: boolean;

        /** The ID of the form a submit button belongs to, when it sits outside it. */
        form?: string;
        onclick?: (event: MouseEvent) => void;
    } = $props();
</script>

<Tooltip.Root disableHoverableContent>
    <Tooltip.Trigger {disabled}>
        {#snippet child({ props })}
            <button {...props} class="icon-button icon-{kind}" {type} {form} {disabled} {onclick} aria-label={label}>
                <Icon size={20} aria-hidden="true" />
            </button>
        {/snippet}
    </Tooltip.Trigger>
    <Tooltip.Portal>
        <Tooltip.Content class="tip" sideOffset={6}>{hint ? `${label} (${hint})` : label}</Tooltip.Content>
    </Tooltip.Portal>
</Tooltip.Root>

<style>
    :global(.tip) {
        z-index: 90;
        max-width: 18rem;
        padding: var(--space-1) var(--space-2);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        background: var(--surface);
        color: var(--text);
        font-size: var(--text-sm);
        pointer-events: none;
    }
</style>
