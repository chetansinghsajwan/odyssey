/** The parts of a keyboard event the task shortcuts look at. */
export type KeyPress = {
    key: string;
    ctrlKey: boolean;
    metaKey: boolean;
    altKey: boolean;
    target: EventTarget | null;
};

/** Reports whether an event came from a field the user is typing in. */
export function isTypingTarget(target: EventTarget | null): boolean {
    const element = target as {
        tagName?: string;
        isContentEditable?: boolean;
    } | null;

    if (!element) {
        return false;
    }

    return (
        element.isContentEditable === true ||
        ["INPUT", "TEXTAREA", "SELECT"].includes(element.tagName ?? "")
    );
}

/** Reports whether a key press is the `N` shortcut for a new task: bare, and not while typing. */
export function isNewTaskShortcut(press: KeyPress): boolean {
    return (
        press.key.toLowerCase() === "n" &&
        !press.ctrlKey &&
        !press.metaKey &&
        !press.altKey &&
        !isTypingTarget(press.target)
    );
}

/** Reports whether a key press is Ctrl+Enter, or Cmd+Enter on a Mac, which submits the dialog. */
export function isSubmitShortcut(press: KeyPress): boolean {
    return press.key === "Enter" && (press.ctrlKey || press.metaKey);
}
