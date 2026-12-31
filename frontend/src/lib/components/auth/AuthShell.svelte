<script lang="ts">
    import Check from "@lucide/svelte/icons/check";
    import type { Snippet } from "svelte";
    import type { AuthStep } from "#lib/auth/steps.ts";
    import { appName } from "#lib/app-name.ts";
    import { period } from "@odyssey/mochi/motion.ts";
    import Logo from "../Logo.svelte";

    let {
        title,
        lead,
        steps = [],
        current = 0,
        children,
    }: {
        title: string;
        lead: string;
        /** The steps listed in the sidebar. Without any, the sidebar shows only the brand. */
        steps?: AuthStep[];
        /** The index of the step being shown. */
        current?: number;
        children: Snippet;
    } = $props();
</script>

<div class="auth">
    <aside class="side">
        <span class="auth-brand"><Logo size={28} />{appName}</span>

        {#if steps.length > 0}
            <span class="progress">Step {current + 1} of {steps.length}</span>
        {/if}

        <div class="pitch">
            <p class="tagline">One stop to manage your life and work.</p>

            {#if steps.length > 0}
                <ol class="steps">
                    {#each steps as step, index (step.title)}
                        <li
                            class="step"
                            class:done={index < current}
                            aria-current={index === current ? "step" : undefined}
                        >
                            <span class="marker">
                                {#if index < current}
                                    <Check size={14} aria-hidden="true" />
                                {:else}
                                    <span class="cap">{index + 1}</span>
                                {/if}
                            </span>
                            <span class="text">
                                <span class="step-title">{step.title}</span>
                                <span class="step-hint">{step.hint}</span>
                            </span>
                        </li>
                    {/each}
                </ol>
            {/if}
        </div>
    </aside>

    <main class="main">
        <div class="auth-form">
            {#key title}
                <header in:period>
                    <h1>{title}</h1>
                    <p class="lead">{lead}</p>
                </header>
            {/key}

            {@render children()}
        </div>
    </main>
</div>

<style>
    .auth {
        display: grid;
        grid-template-columns: 1fr;
        grid-template-rows: auto 1fr;
        min-height: 100dvh;
    }

    .side {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: var(--space-8);
        padding: var(--space-4) max(var(--space-6), env(safe-area-inset-left));
        background: var(--text);
        color: var(--bg);
    }

    .auth-brand {
        display: flex;
        font-family: var(--font-display);
        align-items: center;
        gap: var(--space-2);
        font-size: var(--text-lg);
        font-weight: 600;
    }

    .progress {
        font-size: var(--text-sm);
    }

    .pitch {
        display: none;
        flex-direction: column;
        gap: var(--space-8);
    }

    .tagline {
        margin: 0;
        font-family: var(--font-display);
        font-size: var(--text-xl);
        font-weight: 600;
        line-height: 1.25;
    }

    .steps {
        display: flex;
        flex-direction: column;
        margin: 0;
        padding: 0;
        list-style: none;
    }

    .step {
        position: relative;
        display: flex;
        gap: var(--space-3);
        padding-bottom: var(--space-6);
        color: color-mix(in srgb, var(--bg) 60%, transparent);
    }

    .step:last-child {
        padding-bottom: 0;
    }

    /* The line from one marker down to the next. */
    .step:not(:last-child)::before {
        position: absolute;
        top: 1.875rem;
        bottom: 0.25rem;
        left: calc(0.8125rem - 1px);
        width: 2px;
        background: color-mix(in srgb, var(--bg) 25%, transparent);
        content: "";
    }

    .step.done:not(:last-child)::before {
        background: var(--bg);
    }

    .step[aria-current="step"],
    .step.done {
        color: var(--bg);
    }

    .marker {
        display: inline-flex;
        flex: none;
        align-items: center;
        justify-content: center;
        width: 1.625rem;
        height: 1.625rem;
        border: 2px solid color-mix(in srgb, var(--bg) 40%, transparent);
        border-radius: 50%;
        font-size: var(--text-sm);
        font-weight: 600;
        transition:
            background-color var(--motion),
            border-color var(--motion),
            color var(--motion);
    }

    .step[aria-current="step"] .marker {
        border-color: var(--bg);
        background: var(--bg);
        color: var(--text);
    }

    .step.done .marker {
        border-color: var(--bg);
    }

    .text {
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        padding-top: var(--space-1);
    }

    .step-title {
        font-size: var(--text-md);
        font-weight: 600;
    }

    .step-hint {
        font-size: var(--text-sm);
    }

    .main {
        display: flex;
        align-items: center;
        justify-content: center;
        padding: var(--space-8) max(var(--space-6), env(safe-area-inset-left));
    }

    .auth-form {
        width: min(100%, 34rem);
    }

    /* The form fills its wider column, so the fields and buttons are larger to match. */
    .auth-form :global(.field input) {
        padding: var(--space-3) var(--space-3);
        font-size: var(--text-md);
    }

    .auth-form :global(.field > span) {
        font-size: var(--text-md);
    }

    .auth-form :global(:is(button:is(:not([class]), [class^="svelte-"]:not([class*=" "])), button.wide, button.quiet)) {
        justify-content: center;
        padding: var(--space-3) var(--space-4);
        font-size: var(--text-md);
    }

    header {
        text-align: center;
    }

    h1 {
        margin: 0 0 var(--space-1);
        font-size: var(--text-2xl);
    }

    .lead {
        margin: 0 0 var(--space-8);
        color: var(--text-muted);
        font-size: var(--text-md);
    }

    @media (min-width: 48rem) {
        .auth {
            grid-template-columns: minmax(18rem, 26rem) 1fr;
            grid-template-rows: none;
        }

        .side {
            flex-direction: column;
            align-items: normal;
            justify-content: normal;
            padding: var(--space-8);
        }

        .progress {
            display: none;
        }

        .pitch {
            display: flex;
        }
    }
</style>
