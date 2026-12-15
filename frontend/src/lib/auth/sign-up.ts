import type { AuthStep } from "./steps.ts";

/** The steps of the sign-up form, in order. */
export const signUpSteps: AuthStep[] = [
    { title: "Your details", hint: "Your name and email" },
    { title: "Secure your account", hint: "Choose a password" },
];

/** The fewest characters a password may have. The server enforces the same rule. */
export const minPasswordLength = 8;

/** Reports whether the name and email are filled in enough to move to the password step. */
export function detailsComplete(displayName: string, email: string): boolean {
    return displayName.trim() !== "" && email.includes("@");
}

/**
 * Returns the index of the step to show. The password step is shown only when the URL asks for
 * it and the details are filled in, so a reload on the second step starts again from the first.
 */
export function stepIndex(param: string | null, detailsDone: boolean): number {
    return param === "2" && detailsDone ? 1 : 0;
}

/** Reports whether a password is long enough. */
export function passwordLongEnough(password: string): boolean {
    return password.length >= minPasswordLength;
}
