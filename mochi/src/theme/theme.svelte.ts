import type { ThemeStorage } from "./storage";
import { defaultThemeIds, findTheme, type Theme } from "./themes";

/** The part of a `MediaQueryList` the store uses, so a test can fake it. */
export interface DeviceMode {
    /** True when the device is in dark mode. */
    readonly matches: boolean;

    /** Calls the listener when the device changes between light and dark. */
    addEventListener(
        type: "change",
        listener: (event: { matches: boolean }) => void,
    ): void;
}

/**
 * Which theme is in use. By default the app follows the device's light or dark setting and uses
 * the default theme for it. The user can pick any theme in Settings, and the pick is kept.
 */
export class ThemeStore {
    /** The theme the user picked, or null to follow the device. */
    pickedId = $state<string | null>(null);

    /** True when the device is in dark mode. */
    isDeviceDark = $state(false);

    /** Where the pick is kept between visits. */
    readonly #storage: ThemeStorage;

    /**
     * Creates a store that reads the device mode from `device` and keeps the pick in storage. A
     * stored pick that is no longer a theme is dropped, and `warn` reports it.
     */
    constructor(
        storage: ThemeStorage,
        device: DeviceMode,
        warn: (message: string) => void,
    ) {
        this.#storage = storage;
        this.isDeviceDark = device.matches;

        device.addEventListener("change", (event) => {
            this.isDeviceDark = event.matches;
        });

        const stored = storage.load();

        if (stored !== null && findTheme(stored) === undefined) {
            warn(
                `the stored theme "${stored}" does not exist, so the device theme is used`,
            );
            storage.clear();

            return;
        }

        this.pickedId = stored;
    }

    /** The theme in use: the picked one, else the default for the device's mode. */
    get active(): Theme {
        const id =
            this.pickedId ??
            defaultThemeIds[this.isDeviceDark ? "dark" : "light"];
        const theme = findTheme(id);

        if (theme === undefined) {
            throw new Error(
                `theme "${id}" does not exist: the default theme IDs must name a theme`,
            );
        }

        return theme;
    }

    /** Picks a theme, or null to follow the device again. */
    pick(themeId: string | null): void {
        if (themeId === null) {
            this.pickedId = null;
            this.#storage.clear();

            return;
        }

        if (findTheme(themeId) === undefined) {
            throw new Error(
                `cannot pick theme "${themeId}": it does not exist`,
            );
        }

        this.pickedId = themeId;
        this.#storage.save(themeId);
    }
}
