import type { FinanceApi } from "./api";

/** How long an opened receipt keeps its object URL, so the new tab has time to read it. */
const objectUrlLifetimeMs = 60_000;

/**
 * Opens a receipt in a new tab. The file is fetched with the session's bearer token and shown
 * from an object URL, so the token never goes into a URL. When the browser blocks the new tab,
 * the file is saved instead. It returns the message to show the user, or null on success.
 */
export async function openReceipt(
    api: FinanceApi,
    transactionId: string,
    fileName: string,
): Promise<string | null> {
    const answer = await api.downloadReceipt(transactionId);
    if (!answer.ok) {
        return answer.message;
    }

    const url = URL.createObjectURL(answer.data);

    if (window.open(url, "_blank") === null) {
        const link = document.createElement("a");

        link.href = url;
        link.download = fileName;
        link.click();
    }

    setTimeout(() => URL.revokeObjectURL(url), objectUrlLifetimeMs);

    return null;
}
