/** The text of a chart tooltip. */
export type Tooltip = {
    title: string;
    lines: string[];
};

/** One column of a band: its size and color. */
export type BandPart = {
    value: number;
    color: string;

    /** True for a part of a period that is still running, which is drawn lighter. */
    isFaded: boolean;
};

/**
 * One slot of a column chart, such as a day or a month. The same shape serves single, grouped and
 * stacked columns, so one chart component draws all three.
 */
export type Band = {
    key: string;

    /** The label under the band. */
    label: string;
    parts: BandPart[];

    /** A value written above the band, or an empty string for none. */
    totalLabel: string;
    tooltip: Tooltip;
};

/** How the parts of a band are placed: side by side, or one on top of another. */
export type ColumnMode = "grouped" | "stacked";

/** One point of a line chart. */
export type LineDatum = {
    key: string;
    value: number;

    /** The label under the point. */
    label: string;

    /** The value written beside the point, when it carries one. */
    valueLabel: string;
    tooltip: Tooltip;

    /** True for a period that is still running, whose dot is drawn hollow. */
    isRunning: boolean;
};

/** One headline number, such as the income of a period. */
export type Kpi = {
    label: string;
    value: string;

    /** The CSS color of the value. */
    color: string;
    note: string;
};

/** The numbers of a chart as a table, for the Table view of its card. */
export type TableData = {
    headers: string[];

    /** One row per line, with the same number of cells as there are headers. */
    rows: string[][];
};
