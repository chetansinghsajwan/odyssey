<script lang="ts">
    import Calendar from "@lucide/svelte/icons/calendar";
    import LogOut from "@lucide/svelte/icons/log-out";
    import Settings from "@lucide/svelte/icons/settings";
    import SquareKanban from "@lucide/svelte/icons/square-kanban";
    import Wallet from "@lucide/svelte/icons/wallet";
    import { page } from "$app/state";
    import { appName } from "#lib/app-name.ts";
    import { session } from "#lib/session/current.ts";

    /** The places the sidebar links to. Time is added when it exists. */
    const links = [
        { href: "/", label: "Tasks", icon: SquareKanban },
        { href: "/calendar", label: "Calendar", icon: Calendar },
        { href: "/finance", label: "Finance", icon: Wallet },
        { href: "/settings", label: "Settings", icon: Settings },
    ];

    /** The pages of the Tasks area: the board, the list and the gantt chart. */
    const taskPaths = ["/", "/list", "/gantt"];

    /** A link is current on its own page, Tasks on its three views, and Finance on every page under /finance. */
    function isCurrent(href: string): boolean {
        const path = page.url.pathname;

        if (href === "/") {
            return taskPaths.includes(path);
        }

        return href === "/finance" ? path === href || path.startsWith(`${href}/`) : path === href;
    }
</script>

<nav class="sidebar" aria-label="Main">
    <span class="brand">{appName}</span>

    {#each links as link (link.href)}
        <a
            class="nav-link"
            href={link.href}
            aria-current={isCurrent(link.href) ? "page" : undefined}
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
