import { type IsoDate, monthOf, todayDate } from "@odyssey/mochi/dates.ts";
import type { Finance, LoadState } from "./finance.svelte";
import {
    computeRange,
    previousSpan,
    type RangeChoice,
    type RangeKind,
    startingChoice,
    stepChoice,
} from "./range";
import type { FinanceReport } from "./types";

/**
 * The state of the charts page: which range is chosen, the filters, and the reports that were
 * asked for. The page makes one, so leaving the page forgets it. Each change asks for the report
 * again, and an answer that arrives after a newer request is dropped.
 */
export class Charts {
    /** The range the user picked. */
    choice = $state<RangeChoice>(startingChoice(monthOf(todayDate())));

    /** Only this account is counted, or an empty string for all accounts. */
    accountId = $state("");

    /** Only this tag is counted, or an empty string for any. */
    tagId = $state("");

    /** The category left out of the daily chart, or an empty string for none. */
    leftOutId = $state("");

    /** Today, taken when the page opened, which decides what is still running. */
    today = $state<IsoDate>(todayDate());

    /** The report for the range, or null until it loads. */
    report = $state<FinanceReport | null>(null);

    /** The report for the same days of the month before, for the comparison notes. */
    previousReport = $state<FinanceReport | null>(null);

    /** Where loading is. */
    state = $state<LoadState>("idle");

    /** The message about a failed load, or null. */
    message = $state<string | null>(null);

    /** The dates and shape the report is asked for. */
    range = $derived(computeRange(this.choice, this.today));

    /** The span of the month before that the comparison uses, or null. */
    previous = $derived(previousSpan(this.choice, this.range));

    /** The finance store that asks the API. */
    readonly #finance: Finance;

    /** The number of the latest request, so a slow older answer can be ignored. */
    #latest = 0;

    /** Creates the charts state on top of a finance store. */
    constructor(finance: Finance) {
        this.#finance = finance;
    }

    /** Asks for the report of the current range, and for the month before it when comparing. */
    async load(): Promise<void> {
        const request = ++this.#latest;
        const range = this.range;
        const previous = this.previous;

        this.message = null;

        if (range.isEmpty) {
            this.report = null;
            this.previousReport = null;
            this.state = "ready";

            return;
        }

        this.state = "loading";

        const filters = {
            accountId: this.accountId || undefined,
            tagId: this.tagId || undefined,
        };

        const [current, before] = await Promise.all([
            this.#finance.getReport({
                from: range.from,
                to: range.to,
                granularity: range.granularity,
                ...filters,
            }),
            previous
                ? this.#finance.getReport({
                      from: previous.from,
                      to: previous.to,
                      granularity: "day",
                      ...filters,
                  })
                : Promise.resolve(null),
        ]);

        if (request !== this.#latest) {
            return;
        }

        if (!current.ok) {
            this.state = "failed";
            this.message = current.message;

            return;
        }

        this.report = current.data;
        // The comparison is a nicety, so a failure to load it leaves the note out.
        this.previousReport = before?.ok ? before.data : null;
        this.state = "ready";
    }

    /** Switches to another kind of range, keeping the month it ends in. */
    setKind(kind: RangeKind): Promise<void> {
        this.choice = { ...this.choice, kind };

        return this.load();
    }

    /** Moves the range back or forward by its own length. */
    step(direction: -1 | 1): Promise<void> {
        this.choice = stepChoice(this.choice, direction);

        return this.load();
    }

    /** Sets the dates of the custom range. */
    setCustom(from: IsoDate, to: IsoDate): Promise<void> {
        this.choice = { ...this.choice, customFrom: from, customTo: to };

        return this.load();
    }

    /** Counts only one account, or all of them for an empty string. */
    setAccount(accountId: string): Promise<void> {
        this.accountId = accountId;

        return this.load();
    }

    /** Counts only one tag, or any for an empty string. */
    setTag(tagId: string): Promise<void> {
        this.tagId = tagId;

        return this.load();
    }
}
