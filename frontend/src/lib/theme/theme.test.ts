import { describe, expect, test, vi } from "vitest";
import type { ThemeStorage } from "./storage";
import { type DeviceMode, ThemeStore } from "./theme.svelte";
import { defaultThemeIds, findTheme, themes, toCssVariables } from "./themes";

/** Keeps the pick in memory. */
function memoryStorage(
    stored: string | null = null,
): ThemeStorage & { stored: string | null } {
    const storage = {
        stored,
        load: () => storage.stored,
        save: (id: string) => {
            storage.stored = id;
        },
        clear: () => {
            storage.stored = null;
        },
    };

    return storage;
}

/** A device whose mode a test can change. */
function fakeDevice(isDark: boolean) {
    let listener: (event: { matches: boolean }) => void = () => {};

    const device: DeviceMode = {
        matches: isDark,
        addEventListener: (_type, next) => {
            listener = next;
        },
    };

    return { device, change: (matches: boolean) => listener({ matches }) };
}

describe("the built-in themes", () => {
    test("have unique IDs", () => {
        const ids = themes.map((theme) => theme.id);

        expect(new Set(ids).size).toBe(ids.length);
    });

    test("include the default theme for each mode, in the right mode", () => {
        expect(findTheme(defaultThemeIds.light)?.mode).toBe("light");
        expect(findTheme(defaultThemeIds.dark)?.mode).toBe("dark");
    });

    test("give every theme a color for every token", () => {
        for (const theme of themes) {
            for (const [token, value] of Object.entries(theme.colors)) {
                expect(value, `${theme.id} ${token}`).toMatch(/^#[0-9a-f]{6}$/);
            }
        }
    });

    test("turn into CSS variables", () => {
        const theme = findTheme("ink-dark")!;
        const variables = toCssVariables(theme);

        expect(variables["--bg"]).toBe(theme.colors.bg);
        expect(variables["--text-muted"]).toBe(theme.colors.textMuted);
        expect(variables["color-scheme"]).toBe("dark");
    });
});

describe("ThemeStore", () => {
    test("follows the device by default", () => {
        const light = new ThemeStore(memoryStorage(), fakeDevice(false).device);
        const dark = new ThemeStore(memoryStorage(), fakeDevice(true).device);

        expect(light.active.id).toBe(defaultThemeIds.light);
        expect(dark.active.id).toBe(defaultThemeIds.dark);
    });

    test("changes theme when the device changes mode", () => {
        const { device, change } = fakeDevice(false);
        const store = new ThemeStore(memoryStorage(), device);

        change(true);

        expect(store.active.id).toBe(defaultThemeIds.dark);
    });

    test("uses a picked theme whatever the device mode, and keeps the pick", () => {
        const storage = memoryStorage();
        const store = new ThemeStore(storage, fakeDevice(true).device);

        store.pick("forest-light");

        expect(store.active.id).toBe("forest-light");
        expect(storage.stored).toBe("forest-light");
    });

    test("restores a stored pick", () => {
        const store = new ThemeStore(
            memoryStorage("paper-dark"),
            fakeDevice(false).device,
        );

        expect(store.active.id).toBe("paper-dark");
    });

    test("follows the device again when the pick is cleared", () => {
        const storage = memoryStorage("paper-dark");
        const store = new ThemeStore(storage, fakeDevice(false).device);

        store.pick(null);

        expect(store.active.id).toBe(defaultThemeIds.light);
        expect(storage.stored).toBeNull();
    });

    test("drops a stored theme that no longer exists and says so", () => {
        const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
        const storage = memoryStorage("ayu-dark");
        const store = new ThemeStore(storage, fakeDevice(true).device);

        expect(store.active.id).toBe(defaultThemeIds.dark);
        expect(storage.stored).toBeNull();
        expect(warn).toHaveBeenCalled();

        warn.mockRestore();
    });

    test("refuses to pick a theme that does not exist", () => {
        const store = new ThemeStore(memoryStorage(), fakeDevice(false).device);

        expect(() => store.pick("nope")).toThrow();
    });
});
