<script lang="ts">
    import { mergeProps, Tooltip } from "bits-ui";
    import type { Component, Snippet } from "svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";

    type Icon = Component<{ size?: number; "aria-hidden"?: "true" }>;

    type Props = Omit<HTMLButtonAttributes, "children"> & {
        /**
         * Primary is filled and confirms, danger deletes, quiet does the rest, and link looks like a
         * link. An icon button is quiet unless told otherwise; a button with words is primary.
         */
        kind?: "primary" | "quiet" | "danger" | "link";

        /** A smaller button with smaller words or a smaller icon, for rows, notices and toolbars. */
        small?: boolean;

        /** A button as wide as its container, such as the submit button of a form. */
        wide?: boolean;
        ref?: HTMLButtonElement | null;
    } & (
            | { children: Snippet; icon?: never; label?: never; hint?: never }
            | {
                  children?: never;

                  /** An icon button shows only this icon. */
                  icon: Icon;

                  /** What the button does, in words. Screen readers announce it and the tooltip shows it. */
                  label: string;

                  /** A shortcut added to the tooltip, such as "Ctrl+Enter". */
                  hint?: string;
              }
        );

    let {
        kind,
        small = false,
        wide = false,
        type = "button",
        icon: Icon,
        label,
        hint,
        children,
        class: extra,
        ref = $bindable(null),
        ...rest
    }: Props = $props();

    const look = $derived.by(() => {
        if (Icon !== undefined) {
            return `icon-button icon-${kind ?? "quiet"}`;
        }
        if (kind === "link") {
            return "link-button";
        }
        return kind === undefined || kind === "primary" ? "button" : `button ${kind}`;
    });

    const classes = $derived([look, small && "small", wide && "wide", extra].filter(Boolean).join(" "));
</script>

{#if Icon !== undefined}
    <Tooltip.Root disableHoverableContent>
        <Tooltip.Trigger disabled={rest.disabled ?? undefined}>
            {#snippet child({ props })}
                <button bind:this={ref} {...mergeProps(rest, props)} class={classes} {type} aria-label={label}>
                    <Icon size={small ? 16 : 20} aria-hidden="true" />
                </button>
            {/snippet}
        </Tooltip.Trigger>
        <Tooltip.Portal>
            <Tooltip.Content class="tip" sideOffset={6}>{hint ? `${label} (${hint})` : label}</Tooltip.Content>
        </Tooltip.Portal>
    </Tooltip.Root>
{:else}
    <button bind:this={ref} {...rest} class={classes} {type}>{@render children?.()}</button>
{/if}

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
