import { pad } from "@odyssey/mochi/pad.ts";

/** Writes a length of time as `h:mm:ss`, which is how a running timer reads. */
export function formatClock(seconds: number): string {
    const whole = Math.max(0, Math.floor(seconds));
    const hours = Math.floor(whole / 3600);

    return `${hours}:${pad(Math.floor((whole % 3600) / 60))}:${pad(whole % 60)}`;
}

/**
 * The seconds a running timer has counted at `now`, in milliseconds since the epoch, leaving out
 * its pauses. A paused timer stands still at the moment it was paused.
 */
export function timerSeconds(
    timer: { startedAt: string; pausedAt?: string; pausedSeconds: number },
    now: number,
): number {
    const end =
        timer.pausedAt === undefined ? now : new Date(timer.pausedAt).getTime();

    return Math.max(
        0,
        (end - new Date(timer.startedAt).getTime()) / 1000 -
            timer.pausedSeconds,
    );
}

/** Writes a length of time as `1h 30m`, `45m` or, under a minute, `30s`. */
export function formatDuration(seconds: number): string {
    const minutes = Math.round(seconds / 60);

    if (minutes === 0) {
        return `${Math.max(0, Math.round(seconds))}s`;
    }

    const hours = Math.floor(minutes / 60);

    if (hours === 0) {
        return `${minutes}m`;
    }

    return minutes % 60 === 0 ? `${hours}h` : `${hours}h ${minutes % 60}m`;
}

/** What a user may type for a duration, shown as a hint. */
export const durationHint = "1:30, 1h 30m, 90m or 1.5h";

/**
 * Reads a duration a user typed: `1:30` (hours and minutes), `1h 30m`, `90m`, `1.5h`, or a bare
 * number of minutes. It gives seconds, or null when the text is empty, unreadable or not above zero.
 */
export function parseDuration(text: string): number | null {
    const value = text.trim().toLowerCase();

    const clock = /^(\d+):([0-5]\d)$/.exec(value);

    if (clock) {
        return finish(Number(clock[1]) * 3600 + Number(clock[2]) * 60);
    }

    const parts = /^(?:(\d+(?:\.\d+)?)\s*h)?\s*(?:(\d+(?:\.\d+)?)\s*m)?$/.exec(
        value,
    );

    if (parts && (parts[1] || parts[2])) {
        return finish(
            Number(parts[1] ?? 0) * 3600 + Number(parts[2] ?? 0) * 60,
        );
    }

    return /^\d+(?:\.\d+)?$/.test(value) ? finish(Number(value) * 60) : null;
}

/** Rounds to whole seconds, and rejects zero. */
function finish(seconds: number): number | null {
    const whole = Math.round(seconds);

    return whole > 0 ? whole : null;
}
