<script lang="ts">
    import LogOut from "@lucide/svelte/icons/log-out";
    import Settings from "@lucide/svelte/icons/settings";
    import SquareKanban from "@lucide/svelte/icons/square-kanban";
    import { page } from "$app/state";
    import { appName } from "#lib/app-name.ts";
    import { session } from "#lib/session/current.ts";

    /** The places the sidebar links to. Time and Finance are added when they exist. */
    const links = [
        { href: "/", label: "Tasks", icon: SquareKanban },
        { href: "/settings", label: "Settings", icon: Settings },
    ];
</script>

<nav class="sidebar" aria-label="Main">
    <span class="brand">{appName}</span>

    {#each links as link (link.href)}
        <a
            class="nav-link"
            href={link.href}
            aria-current={page.url.pathname === link.href ? "page" : undefined}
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
