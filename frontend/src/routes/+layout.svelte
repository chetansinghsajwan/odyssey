<script lang="ts">
    import "@fontsource-variable/ibm-plex-sans/wght.css";
    import "../app.css";
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import favicon from "#lib/assets/favicon.svg";
    import { appName } from "#lib/app-name.ts";
    import Sidebar from "#lib/components/Sidebar.svelte";
    import { board, session } from "#lib/session/current.ts";
    import { applyActiveTheme } from "#lib/theme/current.ts";
    import type { LayoutProps } from "./$types";

    let { children }: LayoutProps = $props();

    /** The pages a signed-out user can open. Every other page needs a session. */
    const publicPaths = ["/sign-in", "/sign-up"];

    const isPublicPage = $derived(publicPaths.includes(page.url.pathname));

    onMount(() => {
        void session.restore();
    });

    // Paint the active theme, and repaint when the pick or the device mode changes.
    $effect(() => {
        applyActiveTheme();
    });

    // Send signed-out users to the sign-in page, and signed-in users away from it.
    $effect(() => {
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
</script>

<svelte:head>
    <link rel="icon" href={favicon} />
    <title>{appName}</title>
</svelte:head>

{#if session.status === "loading"}
    <main class="auth-main"><p role="status">Loading…</p></main>
{:else if session.status === "unreachable"}
    <main class="auth-main">
        <div class="card">
            <p class="form-error">
                Could not reach the server. Check your connection and try again.
            </p>
            <button class="button" onclick={() => session.restore()}>Try again</button>
        </div>
    </main>
{:else if isPublicPage}
    <main class="auth-main">
        <p class="brand">{appName}</p>
        {@render children()}
    </main>
{:else}
    <div class="shell">
        <Sidebar />
        <main class="content">
            {@render children()}
        </main>
    </div>
{/if}
