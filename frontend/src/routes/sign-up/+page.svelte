<script lang="ts">
    import { session } from "#lib/session/current.ts";

    let displayName = $state("");
    let email = $state("");
    let password = $state("");

    /** The message from the last failed attempt, or null. */
    let message = $state<string | null>(null);

    /** True while a request is in flight, so the button cannot send it twice. */
    let busy = $state(false);

    /** Creates the account with the typed details and signs in. */
    async function submit(event: SubmitEvent) {
        event.preventDefault();

        busy = true;
        message = null;
        message = await session.signUp(email, password, displayName);
        busy = false;
    }
</script>

<svelte:head>
    <title>Create an account - Odyssey</title>
</svelte:head>

<form class="card" onsubmit={submit}>
    <h1>Create an account</h1>

    <label class="field">
        <span>Name</span>
        <input type="text" autocomplete="name" required bind:value={displayName} />
    </label>

    <label class="field">
        <span>Email</span>
        <input type="email" autocomplete="email" required bind:value={email} />
    </label>

    <label class="field">
        <span>Password (at least 8 characters)</span>
        <input
            type="password"
            autocomplete="new-password"
            required
            minlength="8"
            bind:value={password}
        />
    </label>

    {#if message}
        <p class="form-error" role="alert">{message}</p>
    {/if}

    <button class="button" type="submit" disabled={busy}>Create account</button>

    <p class="form-hint">Already have an account? <a href="/sign-in">Sign in</a>.</p>
</form>
