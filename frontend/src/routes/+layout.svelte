<script lang="ts">
    import Skeleton from "@odyssey/mochi/components/Skeleton.svelte";
    import "@fontsource-variable/inter/wght.css";
    import "../app.css";
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { Tooltip } from "bits-ui";
    import Menu from "@lucide/svelte/icons/menu";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import favicon from "#lib/assets/favicon.svg";
    import { unreachableMessage } from "#lib/api/errors.ts";
    import { appName } from "#lib/app-name.ts";
    import ConfirmHost from "@odyssey/mochi/components/ConfirmHost.svelte";
    import CommandPalette from "#lib/components/CommandPalette.svelte";
    import BottomTabs from "#lib/components/BottomTabs.svelte";
    import Sidebar from "#lib/components/Sidebar.svelte";
    import { watchEdgeSwipe } from "#lib/layout/edge-swipe.ts";
    import { sidebar } from "#lib/layout/current.ts";
    import { leave, period } from "@odyssey/mochi/motion.ts";
    import { palette } from "#lib/palette/palette.svelte.ts";
    import ContextMenu from "@odyssey/mochi/components/ContextMenu.svelte";
    import { habits } from "#lib/habits/current.ts";
    import { mood } from "#lib/mood/current.ts";
    import { notes } from "#lib/notes/current.ts";
    import { time } from "#lib/time/current.ts";
    import { projects } from "#lib/projects/current.ts";
    import { sectionOf } from "#lib/sections.ts";
    import { board, session } from "#lib/session/current.ts";
    import { forgetUser } from "#lib/session/forget.ts";
    import { log } from "#lib/log/current.ts";
    import { applyActiveTheme } from "#lib/theme/current.ts";
    import type { LayoutProps } from "./$types";

    let { children }: LayoutProps = $props();

    /** The pages a signed-out user can open. Every other page needs a session. */
    const publicPaths = ["/sign-in", "/sign-up"];

    const isPublicPage = $derived(publicPaths.includes(page.url.pathname));

    /** Moving to another area swaps the page. Moving inside an area keeps it. */
    const section = $derived(sectionOf(page.url.pathname));

    // A phone's drawer closes when a page opens, so it never covers the page it led to.
    $effect(() => {
        void page.url.pathname;
        sidebar.setDrawer(false);
    });

    // On a phone, a swipe in from the left edge opens the drawer. The menu button stays as the visible way.
    $effect(() =>
        watchEdgeSwipe(() => {
            if (window.matchMedia("(max-width: 48rem)").matches) sidebar.setDrawer(true);
        }),
    );

    /** The ID of the loaded workspace, which changes only when another workspace loads. */
    const workspaceId = $derived(board.workspace?.id);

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
            void goto("/today");
        }
    });

    // Load the workspace when someone signs in, and forget the user's data when they sign out.
    $effect(() => {
        if (session.status === "signed-in") {
            void board.load();
        }

        if (session.status === "signed-out") {
            forgetUser();
        }
    });

    // The projects belong to the workspace, so they load once it is known.
    $effect(() => {
        if (session.status === "signed-in" && workspaceId) {
            void projects.load(workspaceId);
            void notes.load(workspaceId);
            void time.load(workspaceId);
            void habits.load(workspaceId);
            void mood.load(workspaceId);
        }
    });

    /** Ctrl+K, or Cmd+K on a Mac, opens the command palette from any page once signed in. */
    function onkeydown(event: KeyboardEvent) {
        if (session.status === "signed-in" && (event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
            event.preventDefault();
            palette.toggle();
        }
    }
</script>

<svelte:window {onkeydown} />

<svelte:head>
    <link rel="icon" href={favicon} />
    <title>{appName}</title>
</svelte:head>

<Tooltip.Provider delayDuration={500} skipDelayDuration={200}>
{#if session.status === "loading"}
    <main class="auth-main"><Skeleton rows={3} /></main>
{:else if session.status === "unreachable"}
    <main class="auth-main">
        <div class="card">
            <p class="form-error">{unreachableMessage}</p>
            <button onclick={() => session.restore()}>Try again</button>
        </div>
    </main>
{:else if isPublicPage}
    {@render children()}
{:else}
    <div class="shell" class:collapsed={!sidebar.isOpen}>
        <header class="mobile-bar">
            <button
                class="icon-button"
                type="button"
                aria-label="Open the menu"
                onclick={() => sidebar.setDrawer(true)}
            >
                <Menu size={20} aria-hidden="true" />
            </button>
        </header>
        {#if sidebar.isDrawerOpen}
            <button class="scrim drawer-scrim" type="button" aria-label="Close the menu" onclick={() => sidebar.setDrawer(false)}></button>
        {/if}
        <Sidebar />
        <BottomTabs />
        {#if !sidebar.isOpen}
            <button
                class="icon-button sidebar-open"
                type="button"
                aria-label="Show the menu"
                title="Show the menu"
                onclick={() => sidebar.toggle()}
            >
                <ChevronRight size={16} aria-hidden="true" />
            </button>
        {/if}
        <main class="content" class:keeps-padding={section === "today"}>
            <div class="stage">
                {#key section}
                    <div class="page" in:period out:leave>
                        {@render children()}
                    </div>
                {/key}
            </div>
        </main>
    </div>

    {#if palette.isOpen}
        <CommandPalette />
    {/if}

    <ContextMenu onerror={(message, error) => log.error(message, error)} />
{/if}

<ConfirmHost />
</Tooltip.Provider>
