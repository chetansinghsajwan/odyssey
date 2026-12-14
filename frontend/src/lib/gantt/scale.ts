import { monthName, weekdayName } from "../tasks/format";

/** How much of the timeline one screen shows: days, weeks or months. */
export type Zoom = "day" | "week" | "month";

/** The zooms in the order the switcher lists them, with their labels. */
export const zooms: { value: Zoom; label: string }[] = [
    { value: "day", label: "Day" },
    { value: "week", label: "Week" },
    { value: "month", label: "Month" },
];

/** The width of one day column in pixels at each zoom. */
export const dayWidths: Record<Zoom, number> = {
    day: 44,
    week: 18,
    month: 6,
};

/**
 * The hour the working day is drawn from. The API has no working week to read yet, so a day
 * column is drawn as the preset working day: 09:00 for 8 hours. A time outside it is drawn at
 * the nearest edge of the column.
 */
export const workDayStartHour = 9;

/** The length of the drawn working day in hours. */
export const workDayHours = 8;

/** The milliseconds in one day, used on days counted in the viewer's calendar. */
const dayMs = 86_400_000;

/** The days the chart shows before the first task or today, and after the last. */
const marginBeforeDays = 7;
const marginAfterDays = 28;

/** The span of days the chart draws. */
export type DayRange = {
    /** The first day at local midnight. It is always a Monday. */
    start: Date;

    /** How many days the chart covers. It is a whole number of weeks. */
    dayCount: number;
};

/** One labelled cell of the header: a week, a month, a day. */
export type HeaderCell = {
    /** The left edge in pixels. */
    left: number;

    /** The width in pixels. */
    width: number;

    /** The main text. */
    label: string;

    /** A smaller line under the label, such as the weekday letter. Empty when there is none. */
    sublabel: string;

    /** True when the cell is a single day of the weekend. */
    isWeekend: boolean;
};

/** The two rows of the header. */
export type Header = { major: HeaderCell[]; minor: HeaderCell[] };

/** Returns a number of days since the epoch for the calendar day of a time, in the viewer's zone. */
function calendarDay(time: Date): number {
    return Math.round(
        Date.UTC(time.getFullYear(), time.getMonth(), time.getDate()) / dayMs,
    );
}

/** Returns the date at local midnight, a number of days after another date. */
export function addDays(date: Date, days: number): Date {
    return new Date(date.getFullYear(), date.getMonth(), date.getDate() + days);
}

/** Returns the Monday on or before a date, at local midnight. */
function mondayOnOrBefore(date: Date): Date {
    const sinceMonday = (date.getDay() + 6) % 7;

    return addDays(date, -sinceMonday);
}

/**
 * Builds the range of days to draw. It covers every task span and today with a margin, and
 * starts on a Monday so the weeks line up.
 */
export function buildRange(
    spans: { start: number; end: number }[],
    today: Date,
): DayRange {
    let first = addDays(today, -marginBeforeDays).getTime();
    let last = addDays(today, marginAfterDays).getTime();

    for (const span of spans) {
        first = Math.min(first, span.start - marginBeforeDays * dayMs);
        last = Math.max(last, span.end + marginAfterDays * dayMs);
    }

    const start = mondayOnOrBefore(new Date(first));
    const days = calendarDay(new Date(last)) - calendarDay(start) + 1;

    return { start, dayCount: Math.ceil(days / 7) * 7 };
}

/** Returns the day of the range that a time falls on, counted from 0, as a whole number. */
export function dayIndexOf(range: DayRange, time: Date): number {
    return calendarDay(time) - calendarDay(range.start);
}

/**
 * Returns where a time falls on the range, in days from its start, with the part of the working
 * day as the fraction. Everything before the working day is the start of the column and
 * everything after it is the end.
 */
export function dayPositionOf(range: DayRange, time: Date): number {
    const hour =
        time.getHours() + time.getMinutes() / 60 + time.getSeconds() / 3600;
    const fraction = (hour - workDayStartHour) / workDayHours;

    return dayIndexOf(range, time) + Math.min(1, Math.max(0, fraction));
}

/** Returns the time at a position on the range. It reverses `dayPositionOf` inside the working day. */
export function timeAtDayPosition(range: DayRange, position: number): Date {
    const day = Math.floor(position);
    const fraction = position - day;
    const minutes = Math.round(
        (workDayStartHour + fraction * workDayHours) * 60,
    );

    return new Date(
        range.start.getFullYear(),
        range.start.getMonth(),
        range.start.getDate() + day,
        0,
        minutes,
    );
}

/** Returns the pixel position of a time on the chart. */
export function xOfTime(range: DayRange, time: Date, dayWidth: number): number {
    return dayPositionOf(range, time) * dayWidth;
}

/** Returns the date of a day of the range. */
export function dateOfDay(range: DayRange, dayIndex: number): Date {
    return addDays(range.start, dayIndex);
}

/** Reports whether a day of the range is a Saturday or a Sunday. There is no holiday list yet. */
export function isWeekendDay(range: DayRange, dayIndex: number): boolean {
    return dateOfDay(range, dayIndex).getDay() % 6 === 0;
}

/** Returns the width of the whole chart in pixels. */
export function chartWidth(range: DayRange, dayWidth: number): number {
    return range.dayCount * dayWidth;
}

/** Groups the days of the range into runs that share a key, and turns each run into a cell. */
function runsOfDays(
    range: DayRange,
    dayWidth: number,
    keyOf: (date: Date) => string,
    labelOf: (date: Date) => string,
): HeaderCell[] {
    const cells: HeaderCell[] = [];
    let currentKey = "";
    let firstDay = 0;

    const close = (endDay: number) => {
        if (endDay === firstDay) {
            return;
        }

        cells.push({
            left: firstDay * dayWidth,
            width: (endDay - firstDay) * dayWidth,
            label: labelOf(dateOfDay(range, firstDay)),
            sublabel: "",
            isWeekend: false,
        });
    };

    for (let day = 0; day < range.dayCount; day++) {
        const key = keyOf(dateOfDay(range, day));

        if (key !== currentKey) {
            close(day);
            currentKey = key;
            firstDay = day;
        }
    }

    close(range.dayCount);

    return cells;
}

/** Returns the label of a date as "14 Dec". */
function dayAndMonth(date: Date): string {
    return `${date.getDate()} ${monthName(date.getMonth())}`;
}

/** Builds the two header rows for a zoom: weeks over days, months over weeks, years over months. */
export function headerCells(range: DayRange, zoom: Zoom): Header {
    const dayWidth = dayWidths[zoom];

    if (zoom === "day") {
        const major = runsOfDays(
            range,
            dayWidth,
            (date) => String(calendarDay(mondayOnOrBefore(date))),
            dayAndMonth,
        );
        const minor: HeaderCell[] = [];

        for (let day = 0; day < range.dayCount; day++) {
            const date = dateOfDay(range, day);

            minor.push({
                left: day * dayWidth,
                width: dayWidth,
                label: String(date.getDate()),
                sublabel: weekdayName(date.getDay()).slice(0, 1),
                isWeekend: date.getDay() % 6 === 0,
            });
        }

        return { major, minor };
    }

    if (zoom === "week") {
        return {
            major: runsOfDays(
                range,
                dayWidth,
                (date) => `${date.getFullYear()}-${date.getMonth()}`,
                (date) => `${monthName(date.getMonth())} ${date.getFullYear()}`,
            ),
            minor: runsOfDays(
                range,
                dayWidth,
                (date) => String(calendarDay(mondayOnOrBefore(date))),
                (date) => String(date.getDate()),
            ),
        };
    }

    return {
        major: runsOfDays(
            range,
            dayWidth,
            (date) => String(date.getFullYear()),
            (date) => String(date.getFullYear()),
        ),
        minor: runsOfDays(
            range,
            dayWidth,
            (date) => `${date.getFullYear()}-${date.getMonth()}`,
            (date) => monthName(date.getMonth()),
        ),
    };
}
