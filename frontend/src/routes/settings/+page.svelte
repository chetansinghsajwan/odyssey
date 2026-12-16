<script lang="ts">
    import { columnWidthStep, maxColumnWidth, minColumnWidth } from "#lib/board/column-width.ts";
    import { columnWidth } from "#lib/board/current.ts";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import Select from "#lib/components/Select.svelte";
    import { currencyOptions } from "#lib/finance/currencies.ts";
    import { finance } from "#lib/finance/current.ts";
    import { board, session } from "#lib/session/current.ts";
    import { themeStore } from "#lib/theme/current.ts";
    import { themes, type ThemeMode } from "#lib/theme/themes.ts";

    /** The device settings, in the order Settings lists them. */
    const modes: { mode: ThemeMode; title: string }[] = [
        { mode: "light", title: "Light themes" },
        { mode: "dark", title: "Dark themes" },
    ];

    /** True when the app follows the device and no theme is picked. */
    const followsDevice = $derived(themeStore.pickedId === null);

    /** The common currencies and any that the workspace's accounts already use. */
    const currencies = $derived(
        currencyOptions(
            finance.accounts.map((account) => account.currencyCode),
            board.currencyCode,
        ),
    );

    /** What the last currency change came to: saved, or the message that says why not. */
    let currencyResult = $state<{ ok: true } | { ok: false; message: string } | null>(null);

    /** Saves the default currency of the workspace and shows the result. */
    async function saveCurrency(code: string) {
        currencyResult = null;

        const message = await board.setCurrency(code);

        currencyResult = message === null ? { ok: true } : { ok: false, message };
    }
</script>

<svelte:head>
    <title>Settings - Odyssey</title>
</svelte:head>

<PageHeader title="Settings" />

<section class="theme-section">
    <h2>Theme</h2>
    <p>
        The app follows your device's light or dark setting. Pick a theme to use it all the time.
    </p>

    <div class="theme-list">
        <button
            class="theme-option"
            type="button"
            aria-pressed={followsDevice}
            onclick={() => themeStore.pick(null)}
        >
            <strong>Follow the device</strong>
            <span class="form-hint">Now using {themeStore.active.name}.</span>
        </button>
    </div>
</section>

{#each modes as { mode, title } (mode)}
    <section class="theme-section">
        <h2>{title}</h2>

        <div class="theme-list">
            {#each themes.filter((theme) => theme.mode === mode) as theme (theme.id)}
                <button
                    class="theme-option"
                    type="button"
                    aria-pressed={themeStore.pickedId === theme.id}
                    onclick={() => themeStore.pick(theme.id)}
                >
                    <strong>{theme.name}</strong>
                    <span class="theme-swatches" aria-hidden="true">
                        {#each [theme.colors.bg, theme.colors.surface, theme.colors.accent, theme.colors.red, theme.colors.green, theme.colors.yellow, theme.colors.purple] as color (color)}
                            <i style="background: {color}"></i>
                        {/each}
                    </span>
                </button>
            {/each}
        </div>
    </section>
{/each}

<section class="theme-section">
    <h2>Board</h2>
    <p>
        The least width of a column on the task board. Columns grow past it to fill the row, and the
        board scrolls sideways when they do not fit. It is kept on this device.
    </p>

    <div class="width-setting">
        <label for="column-width">Column width</label>
        <input
            id="column-width"
            type="range"
            min={minColumnWidth}
            max={maxColumnWidth}
            step={columnWidthStep}
            value={columnWidth.rem}
            oninput={(event) => columnWidth.set(event.currentTarget.valueAsNumber)}
        />
        <output for="column-width">{columnWidth.rem} rem</output>
        <button
            class="button button-quiet"
            type="button"
            disabled={!columnWidth.isChanged}
            onclick={() => columnWidth.reset()}
        >
            Reset
        </button>
    </div>
</section>

<section class="theme-section">
    <h2>Workspace</h2>
    <p>
        The currency that new accounts and budgets start with, and that totals and charts count.
        Accounts and budgets you already have keep their own currency.
    </p>

    <div class="width-setting">
        <label>
            Default currency
            <Select
                variant="compact"
                label="Default currency"
                options={currencies}
                value={board.currencyCode}
                onchange={saveCurrency}
            />
        </label>
        {#if currencyResult?.ok}
            <span class="form-hint" role="status">Saved.</span>
        {/if}
    </div>

    {#if currencyResult && !currencyResult.ok}
        <p class="form-error" role="alert">{currencyResult.message}</p>
    {/if}
</section>

<section class="theme-section">
    <h2>Account</h2>
    <p>Signed in as {session.user?.email}.</p>
    <button class="button button-quiet" type="button" onclick={() => session.signOut()}>
        Sign out
    </button>
</section>
