/**
 * The currency the app writes an amount in when the amount carries none, which is the current
 * workspace's currency. The board sets it when the workspace loads and when its currency changes,
 * and money formatting reads it, so a page that shows totals follows the workspace.
 */
class DisplayCurrency {
    /** The ISO 4217 code. INR until the workspace loads, which is what existing workspaces use. */
    code = $state("INR");
}

/** The app's one display currency. */
export const displayCurrency = new DisplayCurrency();
