import { Confirm } from "./confirm.svelte";

/** The app's one confirm dialog. */
export const confirmation = new Confirm();

/** Asks a yes or no question in a dialog, in place of the browser's `confirm`. The action names the yes button. */
export const ask = (question: string, action?: string) =>
    confirmation.ask(question, action);
