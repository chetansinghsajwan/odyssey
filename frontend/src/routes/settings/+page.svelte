<script lang="ts">
    import { columnWidthStep, maxColumnWidth, minColumnWidth } from "#lib/board/column-width.ts";
    import { columnWidth } from "#lib/board/current.ts";
    import PageHeader from "#lib/components/PageHeader.svelte";
    import { session } from "#lib/session/current.ts";
    import { themeStore } from "#lib/theme/current.ts";
    import { themes, type ThemeMode } from "#lib/theme/themes.ts";

    /** The device settings, in the order Settings lists them. */
    const modes: { mode: ThemeMode; title: string }[] = [
        { mode: "light", title: "Light themes" },
        { mode: "dark", title: "Dark themes" },
    ];

    /** True when the app follows the device and no theme is picked. */
    const followsDevice = $derived(themeStore.pickedId === null);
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
    <h2>Account</h2>
    <p>Signed in as {session.user?.email}.</p>
    <button class="button button-quiet" type="button" onclick={() => session.signOut()}>
        Sign out
    </button>
</section>
