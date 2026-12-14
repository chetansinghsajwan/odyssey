<script lang="ts">
    import "../app.css";
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import favicon from "#lib/assets/favicon.svg";
    import { appName } from "#lib/app-name.ts";
    import { board, session } from "#lib/session/current.ts";
    import type { LayoutProps } from "./$types";

    let { children }: LayoutProps = $props();

    /** The pages a signed-out user can open. Every other page needs a session. */
    const publicPaths = ["/sign-in", "/sign-up"];

    onMount(() => {
        void session.restore();
    });

    // Send signed-out users to the sign-in page, and signed-in users away from it.
    $effect(() => {
        const isPublicPage = publicPaths.includes(page.url.pathname);

        if (session.status === "signed-out" && !isPublicPage) {
            void goto("/sign-in");
        }

        if (session.status === "signed-in" && isPublicPage) {
            void goto("/");
        }
    });

    // Load the workspace when someone signs in, and forget it when they sign out.
    $effect(() => {
        if (session.status === "signed-in") {
            void board.load();
        }

        if (session.status === "signed-out") {
            board.reset();
        }
    });

    /** True on the pages that show the board, which need the full width. */
    const isWidePage = $derived(!publicPaths.includes(page.url.pathname));
</script>

<svelte:head>
    <link rel="icon" href={favicon} />
    <title>{appName}</title>
</svelte:head>

<header class="app-header">
    <span class="app-name">{appName}</span>

    {#if session.status === "signed-in" && session.user}
        <span>
            {session.user.displayName}
            <button class="button button-quiet" onclick={() => session.signOut()}>Sign out</button>
        </span>
    {/if}
</header>

<main class="app-main" class:wide={isWidePage}>
    {#if session.status === "loading"}
        <p>Loading…</p>
    {:else if session.status === "unreachable"}
        <div class="card">
            <p class="form-error">
                Could not reach the server. Check your connection and try again.
            </p>
            <button class="button" onclick={() => session.restore()}>Try again</button>
        </div>
    {:else}
        {@render children()}
    {/if}
</main>
