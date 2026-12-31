import { Confirm } from "./confirm.svelte";

/** The app's one confirm dialog. */
export const confirmation = new Confirm();

/** Asks a yes or no question in a dialog, in place of the browser's `confirm`. */
export const ask = (question: string) => confirmation.ask(question);
