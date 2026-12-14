/** The most a receipt file can weigh: 10 MB. The server checks it again. */
export const maxReceiptBytes = 10 * 1024 * 1024;

/** The file types a receipt can have. */
export const receiptTypes = ["application/pdf", "image/jpeg", "image/png"];

/** The `accept` value of the file picker. */
export const receiptAccept =
    ".pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png";

/**
 * Checks a file before it is uploaded, so a wrong file is refused at once. It returns the message
 * to show the user, or null when the file is fine.
 */
export function receiptProblem(file: {
    type: string;
    size: number;
    name: string;
}): string | null {
    if (!receiptTypes.includes(file.type)) {
        return `${file.name} is not a PDF, JPEG or PNG file.`;
    }

    if (file.size > maxReceiptBytes) {
        return `${file.name} is larger than 10 MB.`;
    }

    if (file.size === 0) {
        return `${file.name} is empty.`;
    }

    return null;
}

/** Writes a file size for a person, such as `182 KB` or `1.4 MB`. */
export function formatBytes(bytes: number): string {
    if (bytes < 1024) {
        return `${bytes} B`;
    }

    if (bytes < 1024 * 1024) {
        return `${Math.round(bytes / 1024)} KB`;
    }

    return `${(Math.round((bytes * 10) / (1024 * 1024)) / 10).toString()} MB`;
}
