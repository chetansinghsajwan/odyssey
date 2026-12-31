<script lang="ts">
    import SunMedium from "@lucide/svelte/icons/sun-medium";
    import CheckCheck from "@lucide/svelte/icons/check-check";
    import Timer from "@lucide/svelte/icons/timer";
    import DollarSign from "@lucide/svelte/icons/dollar-sign";
    import { page } from "$app/state";
    import { type Section, sectionOf } from "#lib/sections.ts";
    import SlideHighlight from "@odyssey/mochi/components/SlideHighlight.svelte";

    /** The four places a phone reaches in one tap. Every other place is in the sidebar drawer. */
    const tabs: { href: string; label: string; icon: typeof Timer; section: Section }[] = [
        { href: "/today", label: "Today", icon: SunMedium, section: "today" },
        { href: "/tasks", label: "Tasks", icon: CheckCheck, section: "tasks" },
        { href: "/time", label: "Time", icon: Timer, section: "time" },
        { href: "/finance/transactions", label: "Money", icon: DollarSign, section: "finance" },
    ];

    const current = $derived(sectionOf(page.url.pathname));
</script>

<nav class="bottom-tabs" aria-label="Main tabs">
    <SlideHighlight selector='[aria-current="page"]' />

    {#each tabs as tab (tab.href)}
        <a href={tab.href} aria-current={tab.section === current ? "page" : undefined}>
            <tab.icon size={24} aria-hidden="true" />
            <span class="label">{tab.label}</span>
        </a>
    {/each}
</nav>

<style>
    /* Shown on phones only. The tabs float in a frosted pill like the top buttons, and the page scrolls under it. A soft pill slides behind the current icon. */
    .bottom-tabs {
        position: fixed;
        inset: auto var(--space-4) max(var(--space-4), env(safe-area-inset-bottom)) var(--space-4);
        z-index: 10;
        display: flex;
        align-items: center;
        padding: var(--space-1);
        border: 1px solid var(--border);
        border-radius: 999px;
        background: color-mix(in srgb, var(--surface) 35%, transparent);
        -webkit-backdrop-filter: blur(6px) saturate(1.2);
        backdrop-filter: blur(6px) saturate(1.2);
        --highlight: color-mix(in srgb, var(--text) 9%, transparent);
        --highlight-radius: 999px;
    }

    a {
        position: relative;
        z-index: 1;
        display: flex;
        flex: 1;
        align-items: center;
        justify-content: center;
        min-width: 0;
        height: 3.25rem;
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

    @media (min-width: 48rem) {
        .bottom-tabs {
            display: none;
        }
    }
</style>
