<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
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
    import { watchEdgeSwipe } from "@odyssey/mochi/edge-swipe.ts";
    import { watchScrollHide } from "@odyssey/mochi/scroll-hide.ts";
    import { sidebar } from "#lib/layout/current.ts";
    import { shift } from "@odyssey/mochi/motion.ts";
    import { palette } from "#lib/palette/palette.svelte.ts";
    import ContextMenu from "@odyssey/mochi/components/ContextMenu.svelte";
    import { habits } from "#lib/habits/current.ts";
    import { mood } from "#lib/mood/current.ts";
    import { notes } from "#lib/notes/current.ts";
    import { time } from "#lib/time/current.ts";
    import { projects } from "#lib/projects/current.ts";
    import { sectionOf, tabSide } from "#lib/sections.ts";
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

    /** The area on screen, and the side the last area's tab was on: -1 left, 1 right, 0 no tab. */
    let shownSection = sectionOf(page.url.pathname);
    let side: -1 | 0 | 1 = 0;

    // Noted before the page swaps, so both pages' transitions know which way to go.
    $effect.pre(() => {
        side = tabSide(shownSection, section);
        shownSection = section;
    });

    /** How far a page slides when it moves to another tab on a phone. On a wide screen pages only fade. */
    function slideDistance(): number {
        return window.matchMedia("(max-width: 48rem)").matches ? side * 48 : 0;
    }

    /** The next page comes in from its tab's side, and the last one leaves to the other. */
    const pageIn = (node: Element) => shift(node, { x: slideDistance() });
    const pageOut = (node: Element) => {
        // Marks the leaving page, whose fixed top buttons would otherwise show through the next page's.
        node.classList.add("leaving");

        return shift(node, { x: -slideDistance() });
    };

    /** True while a phone's bars step aside for the page, after a scroll down. */
    let areBarsHidden = $state(false);

    // A phone's drawer closes when a page opens, so it never covers the page it led to. Its bars come back.
    $effect(() => {
        void page.url.pathname;
        sidebar.setDrawer(false);
        areBarsHidden = false;
    });

    // On a phone, scrolling down slides the top bar away and shrinks the tabs, and scrolling up brings them back.
    $effect(() =>
        watchScrollHide((isHidden) => {
            areBarsHidden = isHidden && window.matchMedia("(max-width: 48rem)").matches;
        }),
    );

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
            <Button onclick={() => session.restore()}>Try again</Button>
        </div>
    </main>
{:else if isPublicPage}
    {@render children()}
{:else}
    <div class="shell" class:collapsed={!sidebar.isOpen} class:bars-hidden={areBarsHidden}>
        <header class="mobile-bar">
            <Button round icon={Menu} label="Open the menu" onclick={() => sidebar.setDrawer(true)} />
        </header>
        {#if sidebar.isDrawerOpen}
            <button class="scrim drawer-scrim" type="button" aria-label="Close the menu" onclick={() => sidebar.setDrawer(false)}></button>
        {/if}
        <Sidebar />
        <BottomTabs />
        {#if !sidebar.isOpen}
            <Button icon={ChevronRight} label="Show the menu" small class="sidebar-open" onclick={() => sidebar.toggle()} />
        {/if}
        <main class="content" class:keeps-padding={section === "today"}>
            <div class="stage">
                {#key section}
                    <div class="page" in:pageIn out:pageOut>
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
