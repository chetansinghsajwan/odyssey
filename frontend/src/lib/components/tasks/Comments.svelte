<script lang="ts">
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import { ask } from "@odyssey/mochi/confirm/current.ts";
    import SendHorizontal from "@lucide/svelte/icons/send-horizontal";
    import X from "@lucide/svelte/icons/x";
    import Check from "@lucide/svelte/icons/check";
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash";
    import { board, apiClient, session } from "#lib/session/current.ts";
    import type { Task } from "#lib/board/board.svelte.ts";
    import { maxCommentLength, TaskComments, type Comment } from "#lib/tasks/comments.svelte.ts";
    import { formatDayAndTime, formatRelative } from "#lib/tasks/format.ts";
    import { initialsOf } from "#lib/tasks/people.ts";
    import { arrive, collapse } from "@odyssey/mochi/motion.ts";
    import Avatar from "./Avatar.svelte";
    import IconButton from "@odyssey/mochi/components/IconButton.svelte";

    let { task }: { task: Task } = $props();

    const comments = new TaskComments(apiClient, () => board.workspace?.id ?? null);

    /** The text of the composer. */
    let draft = $state("");

    /** The comment being edited, or null. */
    let editingId = $state<string | null>(null);

    /** The text of the comment being edited. */
    let editDraft = $state("");

    /** The time that relative times count from. It moves on every minute. */
    let now = $state(new Date());

    const count = $derived(comments.comments.length);
    const canSend = $derived(draft.trim() !== "" && !comments.busy);
    const canSave = $derived(editDraft.trim() !== "" && !comments.busy);

    $effect(() => {
        editingId = null;
        draft = "";
        void comments.load(task.id);
    });

    $effect(() => {
        const timer = setInterval(() => {
            now = new Date();
        }, 60_000);

        return () => clearInterval(timer);
    });

    /** Reports whether the signed-in user wrote the comment. */
    function isMine(comment: Comment): boolean {
        return session.user !== null && comment.authorId === session.user.id;
    }

    /** Returns the avatar details of a comment's author. */
    function authorOf(comment: Comment) {
        return {
            initials: initialsOf(comment.authorName),
            name: comment.authorName,
            isViewer: isMine(comment),
        };
    }

    /** Adds the comment in the composer. */
    async function send() {
        if (!canSend) {
            return;
        }

        if (await comments.add(draft)) {
            draft = "";
        }
    }

    /** Sends on Ctrl+Enter or Cmd+Enter. */
    function onComposerKey(event: KeyboardEvent) {
        if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
            event.preventDefault();
            void send();
        }
    }

    /** Starts editing a comment. */
    function startEdit(comment: Comment) {
        editingId = comment.id;
        editDraft = comment.body;
    }

    /** Stops editing without saving. */
    function cancelEdit() {
        editingId = null;
    }

    /** Saves the comment being edited. */
    async function saveEdit() {
        if (editingId === null || !canSave) {
            return;
        }

        if (await comments.edit(editingId, editDraft)) {
            editingId = null;
        }
    }

    /** Saves on Ctrl+Enter or Cmd+Enter, and cancels on Escape. */
    function onEditKey(event: KeyboardEvent) {
        if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
            event.preventDefault();
            void saveEdit();
        } else if (event.key === "Escape") {
            event.preventDefault();
            cancelEdit();
        }
    }

    /** Asks before removing a comment. */
    async function remove(comment: Comment) {
        if (!await ask("Delete this comment? This cannot be undone.")) {
            return;
        }

        await comments.remove(comment.id);
    }
</script>

<section class="comments" aria-labelledby="comments-heading-{task.id}">
    <h3 id="comments-heading-{task.id}">
        Comments
    </h3>

    <div aria-live="polite">
        {#if comments.state === "loading" && count === 0}
            <Skeleton rows={2} label="Loading comments" />
        {:else if comments.state === "failed"}
            <p class="form-error" role="alert">{comments.message}</p>
            <button class="quiet small" type="button" onclick={() => comments.load(task.id)}>
                Try again
            </button>
        {:else if count === 0}
            <p class="note">No comments yet</p>
        {:else}
            <ul class="list">
                {#each comments.comments as comment (comment.id)}
                    <li class="comment" in:arrive out:collapse>
                        <Avatar assignee={authorOf(comment)} size={28} />
                        <div class="main">
                            <div class="head">
                                <span class="author">{comment.authorName}</span>
                                <time datetime={comment.createdAt} title={formatDayAndTime(comment.createdAt)}>
                                    {formatRelative(comment.createdAt, now)}
                                </time>
                                {#if comment.updatedAt !== comment.createdAt}
                                    <span class="edited" title={formatDayAndTime(comment.updatedAt)}>(edited)</span>
                                {/if}
                                {#if isMine(comment) && editingId !== comment.id}
                                    <span class="actions">
                                        <button
                                            class="icon-button"
                                            type="button"
                                            aria-label="Edit comment"
                                            disabled={comments.busy}
                                            onclick={() => startEdit(comment)}
                                        >
                                            <Pencil size={14} aria-hidden="true" />
                                        </button>
                                        <button
                                            class="icon-button danger"
                                            type="button"
                                            aria-label="Delete comment"
                                            disabled={comments.busy}
                                            onclick={() => remove(comment)}
                                        >
                                            <Trash size={14} aria-hidden="true" />
                                        </button>
                                    </span>
                                {/if}
                            </div>

                            {#if editingId === comment.id}
                                <label class="sr-only" for="edit-comment-{comment.id}">Edit comment</label>
                                <textarea
                                    id="edit-comment-{comment.id}"
                                    class="input"
                                    rows="3"
                                    maxlength={maxCommentLength}
                                    bind:value={editDraft}
                                    onkeydown={onEditKey}
                                ></textarea>
                                <div class="buttons">
                                    <IconButton icon={Check} label="Save the comment" kind="primary" disabled={!canSave} onclick={saveEdit} />
                                    <IconButton icon={X} label="Cancel" disabled={comments.busy} onclick={cancelEdit} />
                                </div>
                            {:else}
                                <p class="body">{comment.body}</p>
                            {/if}
                        </div>
                    </li>
                {/each}
            </ul>
        {/if}
    </div>

    {#if comments.state !== "failed" && comments.message}
        <p class="form-error" role="alert">{comments.message}</p>
    {/if}

    <form
        class="composer"
        onsubmit={(event) => {
            event.preventDefault();
            void send();
        }}
    >
        <label class="sr-only" for="new-comment-{task.id}">Add a comment</label>
        <textarea
            id="new-comment-{task.id}"
            class="input"
            rows="3"
            placeholder="Add a comment"
            maxlength={maxCommentLength}
            bind:value={draft}
            onkeydown={onComposerKey}
        ></textarea>
        <div class="buttons">
            <IconButton icon={SendHorizontal} label="Comment" hint="Ctrl+Enter" kind="primary" type="submit" disabled={!canSend} />
            <span class="hint">Ctrl+Enter to send</span>
        </div>
    </form>
</section>

<style>
    .comments {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    h3 {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        margin: 0;
        color: var(--text);
        font-size: var(--text-md);
        font-weight: 600;
    }

    .small {
        padding: var(--space-1) var(--space-2);
        font-size: var(--text-sm);
        font-weight: 500;
    }

    .note,
    .hint,
    .edited,
    time {
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .note {
        margin: 0;
    }

    .list {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .comment {
        display: flex;
        gap: var(--space-2);
    }

    .main {
        display: flex;
        flex: 1;
        flex-direction: column;
        gap: var(--space-1);
        min-width: 0;
    }

    .head {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--space-1);
    }

    .author {
        font-size: var(--text-sm);
        font-weight: 600;
        overflow-wrap: anywhere;
    }

    .actions {
        display: inline-flex;
        gap: var(--space-1);
        margin-left: auto;
    }

    .icon-button {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        padding: var(--space-1);
        border: 0;
        border-radius: var(--radius);
        background: transparent;
        color: var(--text-muted);
        cursor: pointer;
        transition:
            background-color var(--motion),
            transform 80ms var(--ease);
    }

    @media (hover: hover) {
        .icon-button:hover:not(:disabled) {
            background: color-mix(in srgb, var(--text) 8%, transparent);
            color: var(--text);
        }
    }

    .icon-button:active:not(:disabled) {
        background: color-mix(in srgb, var(--text) 16%, transparent);
        transform: scale(0.92);
    }

    @media (hover: hover) {
        .icon-button.danger:hover:not(:disabled) {
            background: color-mix(in srgb, var(--danger) 14%, transparent);
            color: var(--danger);
        }
    }

    .icon-button:disabled {
        opacity: 0.6;
        cursor: not-allowed;
    }

    .body {
        margin: 0;
        font-size: var(--text-sm);
        white-space: pre-wrap;
        overflow-wrap: anywhere;
    }

    .composer {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
    }

    .input {
        width: 100%;
        padding: var(--space-2) var(--space-2);
        border: 1px solid var(--field-edge);
        border-radius: var(--radius);
        background: var(--bg);
        color: var(--text);
        font-size: var(--text-md);
        resize: vertical;
    }

    .input:focus-visible {
        border-color: var(--accent);
        outline: 1px solid var(--accent);
        outline-offset: 0;
    }

    .buttons {
        display: flex;
        align-items: center;
        gap: var(--space-2);
    }

    .form-error {
        margin: 0;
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
