<script lang="ts">
    import { RadioGroup } from "bits-ui";
    import Button from "@odyssey/mochi/components/Button.svelte";
    import { columnWidthStep, maxColumnWidth, minColumnWidth } from "@odyssey/mochi/board/column-width.ts";
    import { columnWidth } from "#lib/board/current.ts";
    import PageHeader from "@odyssey/mochi/components/PageHeader.svelte";
    import Avatar from "@odyssey/mochi/components/Avatar.svelte";
    import { avatarAccept } from "#lib/profile/avatar.svelte.ts";
    import { avatar } from "#lib/profile/current.ts";
    import Select from "@odyssey/mochi/components/Select.svelte";
    import { currencyOptions } from "#lib/finance/currencies.ts";
    import { finance } from "#lib/finance/current.ts";
    import { board, session } from "#lib/session/current.ts";
    import { themeStore } from "#lib/theme/current.ts";
    import { themes, type ThemeMode } from "@odyssey/mochi/theme/themes.ts";

    /** The device settings, in the order Settings lists them. */
    const modes: { mode: ThemeMode; title: string }[] = [
        { mode: "light", title: "Light themes" },
        { mode: "dark", title: "Dark themes" },
    ];

    let pictureInput = $state<HTMLInputElement>();
    let isPictureBusy = $state(false);

    /** The message about the last failed picture change, or null. */
    let pictureMessage = $state<string | null>(null);

    /** Uploads the chosen file as the profile picture. */
    async function pickPicture(event: Event & { currentTarget: HTMLInputElement }) {
        const file = event.currentTarget.files?.[0];
        event.currentTarget.value = "";

        if (!file) {
            return;
        }

        isPictureBusy = true;
        const answer = await avatar.upload(file);
        isPictureBusy = false;
        pictureMessage = answer.ok ? null : answer.message;
    }

    /** Removes the profile picture. */
    async function removePicture() {
        isPictureBusy = true;
        const answer = await avatar.remove();
        isPictureBusy = false;
        pictureMessage = answer.ok ? null : answer.message;
    }

    /** The radio value of "Follow the device", which picks no theme. Theme ids never equal it. */
    const followDevice = "device";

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

<!-- One radio group for every theme choice: one tab stop, and the arrow keys move between them. -->
<RadioGroup.Root
    class="theme-group"
    aria-label="Theme"
    value={themeStore.pickedId ?? followDevice}
    onValueChange={(id) => themeStore.pick(id === followDevice ? null : id)}
>
    <section class="theme-section">
        <h2>Theme</h2>
        <p>
            The app follows your device's light or dark setting. Pick a theme to use it all the time.
        </p>

        <div class="theme-list">
            <RadioGroup.Item class="theme-option" value={followDevice}>
                <strong>Follow the device</strong>
                <span class="form-hint">Now using {themeStore.active.name}.</span>
            </RadioGroup.Item>
        </div>
    </section>

    {#each modes as { mode, title } (mode)}
        <section class="theme-section">
            <h2>{title}</h2>

            <div class="theme-list">
                {#each themes.filter((theme) => theme.mode === mode) as theme (theme.id)}
                    <RadioGroup.Item class="theme-option" value={theme.id}>
                        <strong>{theme.name}</strong>
                        <span class="theme-swatches" aria-hidden="true">
                            {#each [theme.colors.bg, theme.colors.surface, theme.colors.accent, theme.colors.danger, theme.colors.success, theme.colors.warning, theme.colors.tag] as color (color)}
                                <i style="background: {color}"></i>
                            {/each}
                        </span>
                    </RadioGroup.Item>
                {/each}
            </div>
        </section>
    {/each}
</RadioGroup.Root>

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
        <Button
            kind="quiet"
            disabled={!columnWidth.isChanged}
            onclick={() => columnWidth.reset()}
        >
            Reset
        </Button>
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

<section class="theme-section" id="account">
    <h2>Account</h2>

    <div class="profile">
        <Avatar name={session.user?.displayName ?? ""} url={avatar.url} size={64} />
        <div class="profile-text">
            <strong>{session.user?.displayName}</strong>
            <span class="form-hint">{session.user?.email}</span>
        </div>
    </div>

    <div class="profile-actions">
        <Button kind="quiet" disabled={isPictureBusy} onclick={() => pictureInput?.click()}>
            {avatar.url ? "Change picture" : "Add a picture"}
        </Button>
        {#if avatar.url}
            <Button kind="quiet" disabled={isPictureBusy} onclick={removePicture}>Remove picture</Button>
        {/if}
        <Button kind="quiet" onclick={() => session.signOut()}>Sign out</Button>
    </div>
    <span class="form-hint">A JPEG or PNG of at most 2 MB.</span>

    <input bind:this={pictureInput} type="file" accept={avatarAccept} hidden onchange={pickPicture} />

    {#if pictureMessage}
        <p class="form-error" role="alert">{pictureMessage}</p>
    {/if}
</section>
