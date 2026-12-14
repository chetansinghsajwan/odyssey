/** Pads a number to two digits. */
function pad(value: number): string {
    return String(value).padStart(2, "0");
}

/**
 * Converts a timestamp from the API to the text a `datetime-local` input shows, in the browser's
 * time zone. A missing timestamp gives an empty string, which is how the input shows "no value".
 */
export function toInputValue(timestamp: string | undefined): string {
    if (!timestamp) {
        return "";
    }

    const date = new Date(timestamp);

    return (
        `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}` +
        `T${pad(date.getHours())}:${pad(date.getMinutes())}`
    );
}

/**
 * Converts the text of a `datetime-local` input, which is in the browser's time zone, to a
 * timestamp for the API. An empty or unreadable value gives undefined, which leaves the field out.
 */
export function fromInputValue(value: string): string | undefined {
    if (!value) {
        return undefined;
    }

    const date = new Date(value);

    return Number.isNaN(date.getTime()) ? undefined : date.toISOString();
}

/** Formats a timestamp for display on a card, such as "Mon 14 Dec, 09:00". */
export function formatMoment(timestamp: string): string {
    return new Date(timestamp).toLocaleString(undefined, {
        weekday: "short",
        day: "numeric",
        month: "short",
        hour: "2-digit",
        minute: "2-digit",
    });
}
