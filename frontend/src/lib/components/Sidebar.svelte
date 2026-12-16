<script lang="ts">
    import CalendarCheck from "@lucide/svelte/icons/calendar-check";
    import Calendar from "@lucide/svelte/icons/calendar";
    import LogOut from "@lucide/svelte/icons/log-out";
    import Settings from "@lucide/svelte/icons/settings";
    import SquareKanban from "@lucide/svelte/icons/square-kanban";
    import Wallet from "@lucide/svelte/icons/wallet";
    import { page } from "$app/state";
    import { appName } from "#lib/app-name.ts";
    import { session } from "#lib/session/current.ts";
    import { type Section, sectionOf } from "#lib/sections.ts";
    import Logo from "./Logo.svelte";
    import SlideHighlight from "./SlideHighlight.svelte";

    /** The places the sidebar links to. Time is added when it exists. */
    const links: { href: string; label: string; icon: typeof Calendar; section: Section }[] = [
        { href: "/today", label: "Today", icon: CalendarCheck, section: "today" },
        { href: "/", label: "Tasks", icon: SquareKanban, section: "tasks" },
        { href: "/calendar", label: "Calendar", icon: Calendar, section: "calendar" },
        { href: "/finance", label: "Finance", icon: Wallet, section: "finance" },
        { href: "/settings", label: "Settings", icon: Settings, section: "settings" },
    ];

    const current = $derived(sectionOf(page.url.pathname));
</script>

<nav class="sidebar" aria-label="Main">
    <SlideHighlight selector='[aria-current="page"]' />

    <span class="brand"><Logo size={22} />{appName}</span>

    {#each links as link (link.href)}
        <a
            class="nav-link"
            href={link.href}
            aria-current={link.section === current ? "page" : undefined}
        >
            <link.icon size={18} aria-hidden="true" />
            {link.label}
        </a>
    {/each}

    <span class="sidebar-spacer"></span>

    {#if session.user}
        <div class="sidebar-user">
            <span>{session.user.displayName}</span>
            <button
                class="icon-button"
                type="button"
                aria-label="Sign out"
                title="Sign out"
                onclick={() => session.signOut()}
            >
                <LogOut size={16} aria-hidden="true" />
            </button>
        </div>
    {/if}
</nav>
