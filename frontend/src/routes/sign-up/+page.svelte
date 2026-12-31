<script lang="ts">
    import Button from "@odyssey/mochi/components/Button.svelte";
    import Check from "@lucide/svelte/icons/check";
    import Eye from "@lucide/svelte/icons/eye";
    import EyeOff from "@lucide/svelte/icons/eye-off";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import {
        detailsComplete,
        minPasswordLength,
        passwordLongEnough,
        signUpSteps,
        stepIndex,
    } from "#lib/auth/sign-up.ts";
    import AuthShell from "#lib/components/auth/AuthShell.svelte";
    import SocialButtons from "#lib/components/auth/SocialButtons.svelte";
    import { period } from "@odyssey/mochi/motion.ts";
    import { session } from "#lib/session/current.ts";

    let displayName = $state("");
    let email = $state("");
    let password = $state("");

    /** True while the password is shown as text. */
    let showPassword = $state(false);

    /** The message from the last failed attempt, or null. */
    let message = $state<string | null>(null);

    /** True while a request is in flight, so the button cannot send it twice. */
    let busy = $state(false);

    let nameInput = $state<HTMLInputElement>();
    let passwordInput = $state<HTMLInputElement>();

    /** The step on screen. The URL holds it, so the browser's Back button returns to the first. */
    const step = $derived(
        stepIndex(page.url.searchParams.get("step"), detailsComplete(displayName, email)),
    );

    const titles = [
        { title: "Create your account", lead: "Start with your name and email." },
        { title: "Choose a password", lead: "You will use it with your email to sign in." },
    ];

    // Put the cursor in the first field of the step that just opened.
    $effect(() => {
        (step === 0 ? nameInput : passwordInput)?.focus();
    });

    /** Moves from the details to the password step. */
    function next(event: SubmitEvent) {
        event.preventDefault();
        void goto("/sign-up?step=2", { reset: false });
    }

    /** Returns to the details step with what was typed kept. */
    function back() {
        void goto("/sign-up", { reset: false });
    }

    /** Creates the account with the typed details and signs in. */
    async function submit(event: SubmitEvent) {
        event.preventDefault();

        busy = true;
        message = null;
        message = await session.signUp(email, password, displayName.trim());
        busy = false;
    }
</script>

<svelte:head>
    <title>Create an account - Odyssey</title>
</svelte:head>

<AuthShell title={titles[step].title} lead={titles[step].lead} steps={signUpSteps} current={step}>
    {#key step}
        <div in:period>
            {#if step === 0}
                <form onsubmit={next}>
                    <label class="field">
                        <span>Name</span>
                        <input
                            type="text"
                            autocomplete="name"
                            required
                            bind:this={nameInput}
                            bind:value={displayName}
                        />
                    </label>

                    <label class="field">
                        <span>Email</span>
                        <input type="email" autocomplete="email" required bind:value={email} />
                    </label>

                    <Button wide type="submit">Continue</Button>
                </form>

                <SocialButtons />
            {:else}
                <form onsubmit={submit}>
                    <div class="field">
                        <label for="sign-up-password">Password</label>
                        <div class="password">
                            <input
                                id="sign-up-password"
                                type={showPassword ? "text" : "password"}
                                autocomplete="new-password"
                                required
                                minlength={minPasswordLength}
                                bind:this={passwordInput}
                                bind:value={password}
                            />
                            <button
                                class="toggle"
                                type="button"
                                aria-label={showPassword ? "Hide password" : "Show password"}
                                aria-pressed={showPassword}
                                onclick={() => (showPassword = !showPassword)}
                            >
                                {#if showPassword}
                                    <EyeOff size={16} aria-hidden="true" />
                                {:else}
                                    <Eye size={16} aria-hidden="true" />
                                {/if}
                            </button>
                        </div>
                    </div>

                    <p class="rule" class:met={passwordLongEnough(password)}>
                        <Check size={14} aria-hidden="true" />
                        At least {minPasswordLength} characters
                    </p>

                    {#if message}
                        <p class="form-error" role="alert">{message}</p>
                    {/if}

                    <div class="actions">
                        <Button kind="quiet" onclick={back}>Back</Button>
                        <Button type="submit" disabled={busy}>Create account</Button>
                    </div>
                </form>
            {/if}
        </div>
    {/key}

    <p class="form-hint">Already have an account? <a href="/sign-in">Sign in</a>.</p>
</AuthShell>

<style>
    .form-hint {
        text-align: center;
    }

    .field label {
        display: block;
        margin-bottom: var(--space-1);
        color: var(--text-muted);
        font-size: var(--text-md);
    }

    .password {
        position: relative;
    }

    .password input {
        padding-right: var(--space-8);
    }

    .toggle {
        position: absolute;
        top: 50%;
        right: 0.25rem;
        display: inline-flex;
        padding: var(--space-1);
        border: 0;
        border-radius: var(--radius);
        background: transparent;
        color: var(--text-muted);
        cursor: pointer;
        transform: translateY(-50%);
    }

    @media (hover: hover) {
        .toggle:hover {
            background: color-mix(in srgb, var(--text) 8%, transparent);
            color: var(--text);
        }
    }

    .toggle:active {
        background: color-mix(in srgb, var(--text) 16%, transparent);
        transform: translateY(-50%) scale(0.92);
    }

    .rule {
        display: flex;
        align-items: center;
        gap: var(--space-1);
        margin: calc(-1 * var(--space-1)) 0 var(--space-4);
        color: var(--text-muted);
        font-size: var(--text-sm);
    }

    .rule.met {
        color: var(--success);
    }

    .actions {
        display: flex;
        gap: var(--space-2);
    }

    .actions :global(button:last-child) {
        flex: 1;
    }
</style>
