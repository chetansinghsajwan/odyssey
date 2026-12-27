<script lang="ts">
    import CalendarCheck from "@lucide/svelte/icons/calendar-check";
    import CheckCheck from "@lucide/svelte/icons/check-check";
    import Timer from "@lucide/svelte/icons/timer";
    import Wallet from "@lucide/svelte/icons/wallet";
    import { page } from "$app/state";
    import { type Section, sectionOf } from "#lib/sections.ts";
    import SlideHighlight from "./SlideHighlight.svelte";

    /** The four places a phone reaches in one tap. Every other place is in the sidebar drawer. */
    const tabs: { href: string; label: string; icon: typeof Timer; section: Section }[] = [
        { href: "/today", label: "Today", icon: CalendarCheck, section: "today" },
        { href: "/tasks/board", label: "Tasks", icon: CheckCheck, section: "tasks" },
        { href: "/time", label: "Time", icon: Timer, section: "time" },
        { href: "/finance/transactions", label: "Money", icon: Wallet, section: "finance" },
    ];

    const current = $derived(sectionOf(page.url.pathname));
</script>

<nav class="bottom-tabs" aria-label="Main tabs">
    <SlideHighlight selector='[aria-current="page"]' />

    {#each tabs as tab (tab.href)}
        <a href={tab.href} aria-current={tab.section === current ? "page" : undefined}>
            <tab.icon size={22} aria-hidden="true" />
            <span class="label">{tab.label}</span>
        </a>
    {/each}
</nav>

<style>
    /* Shown on phones only. A soft pill slides behind the current icon. */
    .bottom-tabs {
        display: none;
    }

    @media (max-width: 48rem) {
        .bottom-tabs {
            position: fixed;
            inset: auto 0 0 0;
            z-index: 10;
            display: flex;
            align-items: center;
            justify-content: space-around;
            padding: 0.375rem 0.5rem max(0.5rem, env(safe-area-inset-bottom));
            background: var(--bg);
            --highlight: color-mix(in srgb, var(--text) 9%, transparent);
            --highlight-radius: 999px;
        }

        a {
            position: relative;
            z-index: 1;
            display: flex;
            flex: 0 1 3.5rem;
            align-items: center;
            justify-content: center;
            min-width: 0;
            height: 2.5rem;
            color: var(--text-muted);
        }

        a[aria-current="page"] {
            color: var(--text);
        }

        /* The name stays for screen readers, which announce it as the link's label. */
        .label {
            position: absolute;
            width: 1px;
            height: 1px;
            overflow: hidden;
            clip-path: inset(50%);
            white-space: nowrap;
        }
    }
</style>
