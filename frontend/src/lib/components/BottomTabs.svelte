<script lang="ts">
    import SunMedium from "@lucide/svelte/icons/sun-medium";
    import CheckCheck from "@lucide/svelte/icons/check-check";
    import Timer from "@lucide/svelte/icons/timer";
    import DollarSign from "@lucide/svelte/icons/dollar-sign";
    import { page } from "$app/state";
    import { type Section, sectionOf } from "#lib/sections.ts";
    import SlideHighlight from "./SlideHighlight.svelte";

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
            justify-content: space-evenly;
            padding: var(--space-1) var(--space-2) max(var(--space-4), env(safe-area-inset-bottom));
            --highlight: color-mix(in srgb, var(--text) 9%, transparent);
            --highlight-radius: 999px;
        }

        /* The bar has no solid fill. This layer covers it and reaches above it. The gradient stays solid behind the icons, then fades in eased steps, so there is no visible band. */
        .bottom-tabs::before {
            content: "";
            position: absolute;
            inset: -4rem 0 0 0;
            background: linear-gradient(to top,
                var(--bg) 0,
                color-mix(in srgb, var(--bg) 100.0%, transparent) 40.0%,
                color-mix(in srgb, var(--bg) 73.8%, transparent) 51.4%,
                color-mix(in srgb, var(--bg) 54.1%, transparent) 60.4%,
                color-mix(in srgb, var(--bg) 38.2%, transparent) 68.2%,
                color-mix(in srgb, var(--bg) 27.8%, transparent) 73.9%,
                color-mix(in srgb, var(--bg) 19.4%, transparent) 79.0%,
                color-mix(in srgb, var(--bg) 12.6%, transparent) 83.8%,
                color-mix(in srgb, var(--bg) 7.5%, transparent) 88.1%,
                color-mix(in srgb, var(--bg) 4.2%, transparent) 91.7%,
                color-mix(in srgb, var(--bg) 2.1%, transparent) 94.6%,
                color-mix(in srgb, var(--bg) 0.8%, transparent) 97.1%,
                color-mix(in srgb, var(--bg) 0.2%, transparent) 98.9%,
                color-mix(in srgb, var(--bg) 0.0%, transparent) 100.0%);
            pointer-events: none;
        }

        a {
            position: relative;
            z-index: 1;
            display: flex;
            flex: 0 1 5.5rem;
            align-items: center;
            justify-content: center;
            min-width: 0;
            height: 2.75rem;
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
