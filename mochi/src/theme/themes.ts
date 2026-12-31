/** Whether a theme is for a light or a dark device setting. */
export type ThemeMode = "light" | "dark";

/** The colors of a theme. Every color in the app comes from one of these. */
export type ThemeColors = {
    /** The page background. */
    bg: string;

    /** Cards, columns, the sidebar and panels, which sit on the page background. */
    surface: string;

    /** Normal text. */
    text: string;

    /** Secondary text, such as labels and dates. */
    textMuted: string;

    /** Thin borders and dividers. */
    border: string;

    /** The brand color, for the main button, the active item and focus. */
    accent: string;

    /** Text on top of the accent color. */
    accentText: string;

    /** The present: the "now" marker and the current stop. Falls back to the accent. */
    now?: string;

    /** Urgent and high priority, errors and delete. */
    danger: string;

    /** Done and credit. */
    success: string;

    /** Medium priority and warnings. */
    warning: string;

    /** Tags. */
    tag: string;

    /**
     * The six category colors, which charts and badges pick by a category's `colorIndex` (1 to 6).
     * A category keeps its color in every chart, so these are the same hues in every theme and only
     * their lightness changes between light and dark themes.
     */
    c1: string;
    c2: string;
    c3: string;
    c4: string;
    c5: string;
    c6: string;
};

/** A named set of colors. */
export type Theme = {
    /** A stable key that is stored when the user picks the theme. */
    id: string;

    /** The name shown in Settings. */
    name: string;

    /** The device setting the theme is for. */
    mode: ThemeMode;

    /** The theme's colors. */
    colors: ThemeColors;
};

/**
 * The built-in themes, in the order Settings lists them. Matcha is the default, with its dark
 * variation for dark devices. Its AMOLED variation is only used when the user picks it.
 */
export const themes: Theme[] = [
    {
        id: "matcha-light",
        name: "Matcha",
        mode: "light",
        colors: {
            bg: "#f7f8f5",
            surface: "#ffffff",
            text: "#1a1f17",
            textMuted: "#5f6659",
            border: "#e6e9e1",
            accent: "#4a7332",
            accentText: "#ffffff",
            now: "#c2410c",
            danger: "#b3261e",
            success: "#2d7a4b",
            warning: "#9a5d00",
            tag: "#6a4fb3",
            c1: "#3b6fd4",
            c2: "#d98200",
            c3: "#2e9b6a",
            c4: "#8a5cc7",
            c5: "#d6456b",
            c6: "#0f9aa8",
        },
    },
    {
        id: "matcha-dark",
        name: "Matcha, dark",
        mode: "dark",
        colors: {
            bg: "#121411",
            surface: "#1a1c18",
            text: "#e9ebe5",
            textMuted: "#9da394",
            border: "#2a2d27",
            accent: "#9cc56f",
            accentText: "#121411",
            now: "#ff9a5c",
            danger: "#ff8a80",
            success: "#7fd9a0",
            warning: "#ffd166",
            tag: "#c3a6ff",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
    {
        // For OLED screens: only the page is pure black, so cards and panels still stand apart.
        id: "matcha-dark-amoled",
        name: "Matcha, AMOLED black",
        mode: "dark",
        colors: {
            bg: "#000000",
            surface: "#141613",
            text: "#e9ebe5",
            textMuted: "#9da394",
            border: "#242720",
            accent: "#9cc56f",
            accentText: "#121411",
            now: "#ff9a5c",
            danger: "#ff8a80",
            success: "#7fd9a0",
            warning: "#ffd166",
            tag: "#c3a6ff",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
    {
        id: "tide-light",
        name: "Tide",
        mode: "light",
        colors: {
            bg: "#e9efec",
            surface: "#f8faf9",
            text: "#0c2b35",
            textMuted: "#4f6b6f",
            border: "#cbd8d4",
            accent: "#145f5e",
            accentText: "#ffffff",
            now: "#b8430f",
            danger: "#b3261e",
            success: "#2d7a4b",
            warning: "#9a5d00",
            tag: "#6a4fb3",
            c1: "#3b6fd4",
            c2: "#d98200",
            c3: "#2e9b6a",
            c4: "#8a5cc7",
            c5: "#d6456b",
            c6: "#0f9aa8",
        },
    },
    {
        id: "tide-dark",
        name: "Tide, deep water",
        mode: "dark",
        colors: {
            bg: "#0a1f27",
            surface: "#12313c",
            text: "#e4eeec",
            textMuted: "#93aeb0",
            border: "#234652",
            accent: "#5cc8c0",
            accentText: "#06232a",
            now: "#ff7a45",
            danger: "#ff8a80",
            success: "#7fd9a0",
            warning: "#ffd166",
            tag: "#c3a6ff",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
    {
        id: "ink-light",
        name: "Ink and amber",
        mode: "light",
        colors: {
            bg: "#f6f5f1",
            surface: "#ffffff",
            text: "#1b2236",
            textMuted: "#667085",
            border: "#dcdde3",
            accent: "#14213d",
            accentText: "#ffffff",
            danger: "#b3261e",
            success: "#2e7d32",
            warning: "#a05f00",
            tag: "#6a4fb3",
            c1: "#3b6fd4",
            c2: "#d98200",
            c3: "#2e9b6a",
            c4: "#8a5cc7",
            c5: "#d6456b",
            c6: "#0f9aa8",
        },
    },
    {
        id: "ink-dark",
        name: "Ink and amber, deep navy",
        mode: "dark",
        colors: {
            bg: "#10141f",
            surface: "#1a2030",
            text: "#eceff5",
            textMuted: "#9aa4b8",
            border: "#2b3347",
            accent: "#fca311",
            accentText: "#11151f",
            danger: "#ff8a80",
            success: "#7cd992",
            warning: "#ffcf5c",
            tag: "#c3a6ff",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
    {
        id: "ink-dark-soft",
        name: "Ink and amber, soft navy",
        mode: "dark",
        colors: {
            bg: "#1b2236",
            surface: "#232c44",
            text: "#eef0f6",
            textMuted: "#a6afc6",
            border: "#34405c",
            accent: "#ffb43a",
            accentText: "#1b2236",
            danger: "#ff9088",
            success: "#86dd9b",
            warning: "#ffd36b",
            tag: "#c9b0ff",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
    {
        id: "ink-dark-charcoal",
        name: "Ink and amber, charcoal",
        mode: "dark",
        colors: {
            bg: "#17181c",
            surface: "#202228",
            text: "#ececf0",
            textMuted: "#9a9ca8",
            border: "#32343c",
            accent: "#f5a623",
            accentText: "#17181c",
            danger: "#ff8c84",
            success: "#84d99a",
            warning: "#ffd166",
            tag: "#c4a8ff",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
    {
        id: "ink-dark-black",
        name: "Ink and amber, ink black",
        mode: "dark",
        colors: {
            bg: "#0b0e17",
            surface: "#121725",
            text: "#e8ebf3",
            textMuted: "#8f99b0",
            border: "#222a3d",
            accent: "#ffb000",
            accentText: "#0b0e17",
            danger: "#ff857b",
            success: "#7bd490",
            warning: "#ffd24d",
            tag: "#bfa0ff",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
    {
        id: "forest-light",
        name: "Forest",
        mode: "light",
        colors: {
            bg: "#f3f6f2",
            surface: "#ffffff",
            text: "#16261c",
            textMuted: "#5d6f63",
            border: "#d5ded6",
            accent: "#2f7d4f",
            accentText: "#ffffff",
            danger: "#b3261e",
            success: "#337c50",
            warning: "#9b6200",
            tag: "#6a4fb3",
            c1: "#3b6fd4",
            c2: "#d98200",
            c3: "#2e9b6a",
            c4: "#8a5cc7",
            c5: "#d6456b",
            c6: "#0f9aa8",
        },
    },
    {
        id: "forest-dark",
        name: "Forest, dark",
        mode: "dark",
        colors: {
            bg: "#0f1713",
            surface: "#17221b",
            text: "#e8f1ea",
            textMuted: "#93a89a",
            border: "#26352b",
            accent: "#5fbf86",
            accentText: "#0b1510",
            danger: "#ff8f84",
            success: "#8fe3a8",
            warning: "#e0b85a",
            tag: "#c3a6ff",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
    {
        id: "paper-light",
        name: "Warm paper",
        mode: "light",
        colors: {
            bg: "#f8f1e7",
            surface: "#fffaf2",
            text: "#2a211b",
            textMuted: "#7a6a5c",
            border: "#e4d6c3",
            accent: "#b24e29",
            accentText: "#ffffff",
            danger: "#a63a2a",
            success: "#487838",
            warning: "#92630b",
            tag: "#7a4fa0",
            c1: "#3b6fd4",
            c2: "#d98200",
            c3: "#2e9b6a",
            c4: "#8a5cc7",
            c5: "#d6456b",
            c6: "#0f9aa8",
        },
    },
    {
        id: "paper-dark",
        name: "Warm paper, dark",
        mode: "dark",
        colors: {
            bg: "#1d1814",
            surface: "#272019",
            text: "#f1e7da",
            textMuted: "#b3a391",
            border: "#3a3027",
            accent: "#e5835a",
            accentText: "#1d1814",
            danger: "#ff8a7a",
            success: "#9bd37e",
            warning: "#e5b25a",
            tag: "#cfa6ee",
            c1: "#4a85f0",
            c2: "#d38000",
            c3: "#2a9f72",
            c4: "#9b6fe0",
            c5: "#e0527a",
            c6: "#1aa3b1",
        },
    },
];

/** The theme used for each device setting when the user has not picked one. */
export const defaultThemeIds: Record<ThemeMode, string> = {
    light: "matcha-light",
    dark: "matcha-dark",
};

/** Returns a theme by its ID, or undefined when there is none. */
export function findTheme(id: string): Theme | undefined {
    return themes.find((theme) => theme.id === id);
}

/**
 * Returns the CSS custom properties that apply a theme, such as `--bg` and `--text-muted`. The
 * `color-scheme` property tells the browser to draw its own controls, such as scroll bars and form
 * fields, in the theme's mode.
 */
export function toCssVariables(theme: Theme): Record<string, string> {
    const { colors } = theme;

    return {
        "color-scheme": theme.mode,
        "--bg": colors.bg,
        "--surface": colors.surface,
        "--text": colors.text,
        "--text-muted": colors.textMuted,
        "--border": colors.border,
        "--accent": colors.accent,
        "--accent-text": colors.accentText,
        "--now": colors.now ?? colors.accent,
        "--danger": colors.danger,
        "--success": colors.success,
        "--warning": colors.warning,
        "--tag": colors.tag,
        "--c1": colors.c1,
        "--c2": colors.c2,
        "--c3": colors.c3,
        "--c4": colors.c4,
        "--c5": colors.c5,
        "--c6": colors.c6,
        // Dark themes show depth with a lighter surface, not a shadow.
        "--shadow-card":
            theme.mode === "dark" ? "none" : "0 6px 20px rgb(12 43 53 / 7%)",
        "--shadow-dialog":
            theme.mode === "dark" ? "none" : "0 24px 60px rgb(12 43 53 / 18%)",
    };
}
