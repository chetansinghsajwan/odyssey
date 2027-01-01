<script lang="ts">
    import type { Snippet } from "svelte";
    import { sheetDrag } from "../sheet-drag.ts";

    let {
        left,
        right,
    }: {
        /** The buttons at the left end, such as close. */
        left?: Snippet;
        /** The buttons at the right end, such as a menu and save. */
        right?: Snippet;
    } = $props();

    const drag = sheetDrag();
</script>

<!--
    The top of a dialog: round icon buttons at each end. On a phone, where the dialog is a bottom
    sheet, a handle shows it is a sheet, and a drag down on the header pulls the sheet shut.
-->
<header class="dialog-header" {@attach drag}>
    <span class="handle" aria-hidden="true"><span></span></span>
    {@render left?.()}
    <span class="grow"></span>
    {@render right?.()}
</header>

<style>
    .dialog-header {
        position: relative;
        z-index: 2;
        display: flex;
        flex: none;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-4) var(--space-3) 0;
        touch-action: none;
    }

    /* Content fades out under the header instead of meeting it at a hard edge. */
    .dialog-header::after {
        position: absolute;
        top: 100%;
        right: 0;
        left: 0;
        height: 1.75rem;
        background: linear-gradient(var(--surface), color-mix(in srgb, var(--surface) 85%, transparent) 30%, transparent);
        content: "";
        pointer-events: none;
    }

    .grow {
        flex: 1;
    }

    .handle {
        position: absolute;
        top: var(--space-2);
        left: 50%;
        translate: -50% 0;
    }

    .handle span {
        display: block;
        width: 2.5rem;
        height: 5px;
        border-radius: 999px;
        background: var(--handle);
    }

    @media (min-width: 48rem) {
        .dialog-header {
            padding: var(--space-4) var(--space-4) 0;
            touch-action: auto;
        }

        .handle {
            display: none;
        }
    }
</style>
