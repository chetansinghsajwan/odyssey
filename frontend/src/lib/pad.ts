/** Pads a number with leading zeros to a width, two digits by default. */
export function pad(value: number, width = 2): string {
    return String(value).padStart(width, "0");
}
