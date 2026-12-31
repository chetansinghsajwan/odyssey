<script lang="ts">
    import { providers, unavailableMessage, type Provider } from "#lib/auth/providers.ts";
    import { collapse } from "@odyssey/mochi/motion.ts";
    import ProviderIcon from "./ProviderIcon.svelte";

    /** What to tell the person after they pick a provider, or null before they do. */
    let notice = $state<string | null>(null);

    /** The providers are not connected yet, so a pick only explains that. */
    function pick(provider: Provider) {
        notice = unavailableMessage(provider);
    }
</script>

<div class="social">
    <p class="divider"><span>Or continue with</span></p>

    <div class="grid">
        {#each providers as provider (provider.id)}
            <button
                class="provider"
                type="button"
                aria-label="Continue with {provider.name}"
                onclick={() => pick(provider)}
            >
                <ProviderIcon provider={provider.id} />
                {provider.name}
            </button>
        {/each}
    </div>

    <div aria-live="polite">
        {#if notice}
            <p class="notice" transition:collapse>{notice}</p>
        {/if}
    </div>
</div>

<style>
    .social {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        margin-top: var(--space-4);
    }

    .divider {
        display: flex;
        align-items: center;
        gap: var(--space-3);
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .divider::before,
    .divider::after {
        flex: 1;
        height: 1px;
        background: var(--border);
        content: "";
    }

    .grid {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: var(--space-2);
    }

    .provider {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        gap: var(--space-2);
        padding: var(--space-3);
        border: 0;
        border-radius: var(--radius);
        background: var(--surface);
        color: var(--text);
        font-size: var(--text-md);
        font-weight: 500;
        cursor: pointer;
        transition:
            background-color var(--motion),
            transform 80ms var(--ease);
    }

    @media (hover: hover) {
        .provider:hover {
            background: color-mix(in srgb, var(--text) 8%, var(--surface));
        }
    }

    .provider:active {
        background: color-mix(in srgb, var(--text) 16%, var(--surface));
        transform: scale(0.98);
    }

    .notice {
        margin: 0;
        color: var(--text-muted);
        font-size: var(--text-sm);
    }
</style>
