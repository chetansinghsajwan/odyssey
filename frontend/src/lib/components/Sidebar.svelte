<script lang="ts">
    import SunMedium from "@lucide/svelte/icons/sun-medium";
    import Calendar from "@lucide/svelte/icons/calendar";
    import X from "@lucide/svelte/icons/x";
    import LogOut from "@lucide/svelte/icons/log-out";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import Settings from "@lucide/svelte/icons/settings";
    import CheckCheck from "@lucide/svelte/icons/check-check";
    import ListChecks from "@lucide/svelte/icons/list-checks";
    import NotebookPen from "@lucide/svelte/icons/notebook-pen";
    import FolderKanban from "@lucide/svelte/icons/folder-kanban";
        import Timer from "@lucide/svelte/icons/timer";
    import Tag from "@lucide/svelte/icons/tag";
    import DollarSign from "@lucide/svelte/icons/dollar-sign";
    import { page } from "$app/state";
    import { appName } from "#lib/app-name.ts";
    import { sidebar } from "#lib/layout/current.ts";
    import { session } from "#lib/session/current.ts";
    import { type Section, sectionOf } from "#lib/sections.ts";
    import Logo from "./Logo.svelte";
    import SlideHighlight from "@odyssey/mochi/components/SlideHighlight.svelte";

    /** The places the sidebar links to. */
    const links: {
        href: string;
        label: string;
        icon: typeof Calendar;
        section: Section;
        /** True for the four places that are also tabs at the bottom of a phone. */
        tab?: boolean;
    }[] = [
        { href: "/today", label: "Today", icon: SunMedium, section: "today", tab: true },
        { href: "/tasks", label: "Tasks", icon: CheckCheck, section: "tasks", tab: true },
        { href: "/tags", label: "Tags", icon: Tag, section: "tags" },
        { href: "/calendar", label: "Calendar", icon: Calendar, section: "calendar" },
        { href: "/finance/transactions", label: "Money", icon: DollarSign, section: "finance", tab: true },
        { href: "/time", label: "Time", icon: Timer, section: "time", tab: true },
        { href: "/projects", label: "Projects", icon: FolderKanban, section: "projects" },
        { href: "/habits", label: "Habits", icon: ListChecks, section: "habits" },
        { href: "/notes", label: "Notes", icon: NotebookPen, section: "notes" },
        { href: "/settings", label: "Settings", icon: Settings, section: "settings" },
    ];

    const current = $derived(sectionOf(page.url.pathname));
</script>

<nav class="sidebar" class:drawer-open={sidebar.isDrawerOpen} aria-label="Main">
    <SlideHighlight selector='[aria-current="page"]' />

    <div class="sidebar-head">
        <span class="brand"><Logo size={22} />{appName}</span>
        <button
            class="icon-button hide-menu"
            type="button"
            aria-label="Hide the menu"
            title="Hide the menu"
            onclick={() => sidebar.toggle()}
        >
            <ChevronLeft size={16} aria-hidden="true" />
        </button>
        <button
            class="icon-button close-drawer"
            type="button"
            aria-label="Close the menu"
            onclick={() => sidebar.setDrawer(false)}
        >
            <X size={16} aria-hidden="true" />
        </button>
    </div>

    {#each links as link (link.href)}
        <a
            class="nav-link"
            class:in-tabs={link.tab}
            href={link.href}
            aria-current={link.section === current ? "page" : undefined}
        >
            <link.icon size={18} aria-hidden="true" />
            <span class="label">{link.label}</span>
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
