<script lang="ts">
    import { session } from "#lib/session/current.ts";
</script>

{#if session.user}
    <h1>Welcome, {session.user.displayName}</h1>
    <p>You are signed in as {session.user.email}. One stop to manage your life and work.</p>
{/if}
