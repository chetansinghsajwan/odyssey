/** The one question the app is asking, and the way to answer it. */
export class Confirm {
    /** The question on screen, or null when none is. */
    question = $state<string | null>(null);

    /** What the button that agrees says, such as "Delete" or "Discard". */
    action = $state("Delete");

    #answer: ((yes: boolean) => void) | null = null;

    /** Shows the question and resolves to true on the action, or false on Cancel, Escape or a press outside. */
    ask(question: string, action = "Delete"): Promise<boolean> {
        this.#answer?.(false);
        this.question = question;
        this.action = action;

        return new Promise((resolve) => {
            this.#answer = resolve;
        });
    }

    /** Closes the question with the answer. */
    answer(yes: boolean): void {
        this.question = null;
        this.#answer?.(yes);
        this.#answer = null;
    }
}
