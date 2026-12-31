<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import AuthShell from "#lib/components/auth/AuthShell.svelte";
    import SocialButtons from "#lib/components/auth/SocialButtons.svelte";
    import { session } from "#lib/session/current.ts";

    let email = $state("");
    let password = $state("");

    /** The message from the last failed attempt, or null. */
    let message = $state<string | null>(null);

    /** True while a request is in flight, so the button cannot send it twice. */
    let busy = $state(false);

    /** Signs in with the typed email and password. */
    async function submit(event: SubmitEvent) {
        event.preventDefault();

        busy = true;
        message = null;
        message = await session.signIn(email, password);
        busy = false;
    }
</script>

<svelte:head>
    <title>Sign in - Odyssey</title>
</svelte:head>

<AuthShell title="Welcome back" lead="Sign in to pick up where you left off.">
    <form onsubmit={submit}>
        <label class="field">
            <span>Email</span>
            <input type="email" autocomplete="email" required bind:value={email} />
        </label>

        <label class="field">
            <span>Password</span>
            <input type="password" autocomplete="current-password" required bind:value={password} />
        </label>

        {#if message}
            <p class="form-error" role="alert">{message}</p>
        {/if}

        <Button wide type="submit" disabled={busy}>Sign in</Button>
    </form>

    <SocialButtons />

    <p class="form-hint">No account yet? <a href="/sign-up">Create one</a>.</p>
</AuthShell>

<style>
    .form-hint {
        text-align: center;
    }
</style>
