<script lang="ts">
    import FileText from "@lucide/svelte/icons/file-text";
    import Upload from "@lucide/svelte/icons/upload";
    import X from "@lucide/svelte/icons/x";
    import { formatBytes, receiptAccept, receiptProblem } from "#lib/finance/receipt.ts";
    import type { Receipt } from "#lib/finance/types.ts";

    let {
        file = $bindable(),
        removeExisting = $bindable(),
        existing,
    }: {
        file: File | null;
        removeExisting: boolean;
        existing: Receipt | undefined;
    } = $props();

    let input = $state<HTMLInputElement>();
    let isDragging = $state(false);
    let problem = $state<string | null>(null);

    /** The receipt shown: the new file, else the one the transaction already has. */
    const shown = $derived(
        file
            ? { name: file.name, size: file.size }
            : existing && !removeExisting
              ? { name: existing.fileName, size: existing.sizeBytes }
              : null,
    );

    /** Takes a chosen or dropped file when it is a PDF, JPEG or PNG of at most 10 MB. */
    function take(chosen: File | undefined) {
        if (!chosen) {
            return;
        }

        const found = receiptProblem(chosen);
        problem = found;

        if (found === null) {
            file = chosen;
        }
    }

    /** Drops the shown receipt: the new file, or the existing one when there is no new file. */
    function clear() {
        problem = null;

        if (file) {
            file = null;

            return;
        }

        removeExisting = true;
    }
</script>

<div class="field">
    <span class="label">Receipt</span>

    {#if shown}
        <div class="file">
            <FileText size={16} aria-hidden="true" />
            <span class="name">{shown.name} <small>{formatBytes(shown.size)}</small></span>
            <button type="button" class="clear" aria-label="Remove the receipt" onclick={clear}>
                <X size={14} aria-hidden="true" />
            </button>
        </div>
    {:else}
        <button
            class="drop"
            class:dragging={isDragging}
            type="button"
            onclick={() => input?.click()}
            ondragover={(event) => {
                event.preventDefault();
                isDragging = true;
            }}
            ondragleave={() => (isDragging = false)}
            ondrop={(event) => {
                event.preventDefault();
                isDragging = false;
                take(event.dataTransfer?.files[0]);
            }}
        >
            <Upload size={16} aria-hidden="true" />
            Drop a receipt or choose a file
            <small>PDF, JPEG or PNG, up to 10 MB</small>
        </button>
    {/if}

    <input
        bind:this={input}
        type="file"
        accept={receiptAccept}
        hidden
        onchange={(event) => {
            take(event.currentTarget.files?.[0]);
            event.currentTarget.value = "";
        }}
    />

    {#if problem}
        <p class="problem" role="alert">{problem}</p>
    {/if}
</div>

<style>
    .field {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
    }

    .label {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .drop {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-2);
        border: 1px dashed var(--border);
        border-radius: var(--radius);
        background: transparent;
        color: var(--text-muted);
        font-size: var(--text-sm);
        text-align: left;
        cursor: pointer;
    }

    .drop.dragging {
        border-color: var(--accent);
        color: var(--text);
    }

    @media (hover: hover) {
        .drop:hover {
            border-color: var(--accent);
            color: var(--text);
        }
    }

    .drop small {
        margin-left: auto;
        font-size: var(--text-2xs);
    }

    .file {
        display: flex;
        align-items: center;
        gap: var(--space-2);
        padding: var(--space-2) var(--space-2);
        border: 1px solid var(--border);
        border-radius: var(--radius);
        font-size: var(--text-sm);
    }

    .name {
        flex: 1;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .name small {
        color: var(--text-muted);
    }

    .clear {
        display: inline-flex;
        padding: var(--space-1);
        border: 0;
        background: none;
        border-radius: var(--radius);
        color: var(--text-muted);
        cursor: pointer;
        transition:
            background-color var(--motion),
            transform 80ms var(--ease);
    }

    @media (hover: hover) {
        .clear:hover {
            background: color-mix(in srgb, var(--text) 8%, transparent);
            color: var(--text);
        }
    }

    .clear:active {
        background: color-mix(in srgb, var(--text) 16%, transparent);
        transform: scale(0.92);
    }

    .problem {
        margin: 0;
        color: var(--danger);
        font-size: var(--text-sm);
    }
</style>
