import { browserThemeStorage } from "./storage";
import { ThemeStore } from "./theme.svelte";
import { toCssVariables } from "./themes";

/** The app's one theme store. Settings picks a theme on it, and the layout applies it. */
export const themeStore = new ThemeStore(
    browserThemeStorage,
    window.matchMedia("(prefers-color-scheme: dark)"),
);

/** Writes the active theme's colors onto the page, which is how every component gets them. */
export function applyActiveTheme(): void {
    const root = document.documentElement;

    for (const [name, value] of Object.entries(
        toCssVariables(themeStore.active),
    )) {
        root.style.setProperty(name, value);
    }
}
