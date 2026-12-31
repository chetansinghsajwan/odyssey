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

        /**
         * An icon button drawn as a frosted circle, for bars that float over the page, such as a
         * phone's top bar and a sheet's header. A primary one is a filled circle.
         */
        round?: boolean;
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
        round = false,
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

    const classes = $derived([look, small && "small", wide && "wide", round && "round", extra].filter(Boolean).join(" "));
</script>

{#if Icon !== undefined}
    <Tooltip.Root disableHoverableContent>
        <Tooltip.Trigger disabled={rest.disabled ?? undefined}>
            {#snippet child({ props })}
                <button
                    bind:this={ref}
                    {...mergeProps(rest, props)}
                    class={classes}
                    {type}
                    aria-label={label}
                >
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
    /*
     * Mochi's layer, so any rule of a page or component beats these whatever its specificity. The
     * layer order is repeated here in case this sheet loads before the global styles.
     */
    @layer reset, mochi.base, mochi.components;

    @layer mochi.components {
        /* The filled button. */
        .button {
            display: inline-flex;
            align-items: center;
            gap: var(--space-1);
            padding: var(--space-2) var(--space-3);
            border: 1px solid transparent;
            border-radius: var(--radius);
            background: var(--accent);
            color: var(--accent-text);
            font-weight: 600;
            cursor: pointer;
            transition: background-color var(--motion);
        }

        @media (hover: hover) {
            .button:hover:not(:disabled) {
                background: color-mix(in srgb, var(--accent) 88%, var(--text));
            }
        }

        .button:is(:active, .pressed):not(:disabled) {
            background: color-mix(in srgb, var(--accent) 74%, var(--text));
        }

        .button:disabled {
            opacity: 0.6;
            cursor: not-allowed;
        }

        /* A quiet or danger button has no border: the colored words are enough, and the tint answers. */
        .button.quiet {
            --tone: var(--text);
            background: transparent;
            color: var(--tone);
        }

        .button.danger {
            --tone: var(--danger);
            background: transparent;
            color: var(--tone);
        }

        .button.small {
            padding: var(--space-1) var(--space-2);
            font-size: var(--text-sm);
            font-weight: 500;
        }

        .button.wide {
            justify-content: center;
            width: 100%;
        }

        @media (hover: hover) {
            .button.quiet:hover:not(:disabled),
            .button.danger:hover:not(:disabled) {
                background: color-mix(in srgb, var(--tone) 14%, transparent);
            }
        }

        .button.quiet:is(:active, .pressed):not(:disabled),
        .button.danger:is(:active, .pressed):not(:disabled) {
            background: color-mix(in srgb, var(--tone) 26%, transparent);
        }

        /*
         * An icon button is just a colored icon. Each state answers the user: a tint of the color fills the
         * button on hover, a stronger tint shows a click, and a ring shows focus. The swell on press comes from
         * press.ts, for every button.
         */
        .icon-button {
            --tone: var(--text);
            display: inline-flex;
            align-items: center;
            justify-content: center;
            width: 3.25rem;
            height: 3.25rem;
            padding: 0;
            border: 0;
            border-radius: var(--radius);
            background: transparent;
            color: var(--tone);
            cursor: pointer;
            transition: background-color var(--motion);
        }

        /* A small icon button, for rows and notices, fits its icon. */
        .icon-button.small {
            width: auto;
            height: auto;
            padding: var(--space-2);
        }

        .icon-primary {
            --tone: var(--accent);
        }

        .icon-danger {
            --tone: var(--danger);
        }

        .icon-button:disabled {
            opacity: 0.6;
            cursor: not-allowed;
        }

        @media (hover: hover) {
            .icon-button:hover:not(:disabled) {
                background: color-mix(in srgb, var(--tone) 14%, transparent);
            }
        }

        .icon-button:is(:active, .pressed):not(:disabled) {
            background: color-mix(in srgb, var(--tone) 26%, transparent);
        }

        /*
         * A round button: the page shows through it, blurred. The main action is a filled circle, and
         * an open menu or panel shows in the accent.
         */
        .icon-button.round {
            flex: none;
            border: 1px solid var(--border);
            border-radius: 50%;
            background: color-mix(in srgb, var(--surface) 35%, transparent);
            -webkit-backdrop-filter: blur(6px) saturate(1.2);
            backdrop-filter: blur(6px) saturate(1.2);
        }

        .icon-primary.round {
            border: 0;
            background: var(--accent);
            color: var(--accent-text);
        }

        @media (hover: hover) {
            .icon-primary.round:hover:not(:disabled) {
                background: color-mix(in srgb, var(--accent) 88%, var(--text));
            }
        }

        .icon-primary.round:is(:active, .pressed):not(:disabled) {
            background: color-mix(in srgb, var(--accent) 74%, var(--text));
        }

        .icon-button.round[aria-expanded="true"] {
            border-color: var(--accent);
            color: var(--accent);
        }

        .link-button {
            padding: 0;
            border: 0;
            background: none;
            color: inherit;
            text-decoration: underline;
            cursor: pointer;
        }

        /* Touch screens get larger targets. */
        @media (pointer: coarse) {
            .button,
            .icon-button.small {
                min-height: 2.75rem;
            }

            .icon-button.small {
                min-width: 2.75rem;
            }
        }
    }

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
