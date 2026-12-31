/** The one question the app is asking, and the way to answer it. */
export class Confirm {
    /** The question on screen, or null when none is. */
    question = $state<string | null>(null);

    #answer: ((yes: boolean) => void) | null = null;

    /** Shows the question and resolves to true on Delete, or false on Cancel, Escape or a press outside. */
    ask(question: string): Promise<boolean> {
        this.#answer?.(false);
        this.question = question;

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
