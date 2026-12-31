import type { IsoDate } from "@odyssey/mochi/dates.ts";
import type { Outcome, Transaction } from "../finance/types";
import type { DateSpan } from "./range";

/** Reads the transactions on or between two dates. The finance API does this. */
export type FetchTransactions = (
    from: IsoDate,
    to: IsoDate,
) => Promise<Outcome<Transaction[]>>;

/**
 * The transactions of the days the calendar shows. It reads the visible range from the server,
 * and when the person moves on before an answer comes, it drops that answer, so a slow reply for
 * a month already left never overwrites the month on screen.
 */
export class CalendarData {
    /** The transactions of the last range that loaded. */
    transactions = $state<Transaction[]>([]);

    /** Where loading is: `idle` before the first load, `ready` once the range is here. */
    state = $state<"idle" | "loading" | "ready" | "failed">("idle");

    /** The message about the last failed load, or null. */
    message = $state<string | null>(null);

    /** The range that was asked for last, which a reload asks for again. */
    #span: DateSpan | null = null;

    /** Counts the requests, so an old answer can tell it was overtaken. */
    #latest = 0;

    readonly #fetch: FetchTransactions;

    /** Creates the store on top of the call that reads a range. */
    constructor(fetch: FetchTransactions) {
        this.#fetch = fetch;
    }

    /** Reads the transactions of a range. Only the answer to the newest request is kept. */
    async load(span: DateSpan): Promise<void> {
        this.#span = span;

        const request = ++this.#latest;

        this.state = "loading";
        this.message = null;

        const answer = await this.#fetch(span.from, span.to);

        if (request !== this.#latest) {
            return;
        }

        if (!answer.ok) {
            this.state = "failed";
            this.message = answer.message;

            return;
        }

        this.transactions = answer.data;
        this.state = "ready";
    }

    /** Reads the last range again, such as after a transaction was edited or deleted. */
    async reload(): Promise<void> {
        if (this.#span) {
            await this.load(this.#span);
        }
    }

    /** Forgets everything, for when the user signs out. */
    reset(): void {
        this.#latest++;
        this.#span = null;
        this.transactions = [];
        this.state = "idle";
        this.message = null;
    }
}
