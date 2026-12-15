/** The sign-in providers offered beside the email form. */
export type ProviderId = "google" | "apple" | "microsoft" | "github";

export type Provider = {
    id: ProviderId;

    /** The name shown on the button. */
    name: string;
};

/** The providers in the order they are shown. None of them is connected to a backend yet. */
export const providers: Provider[] = [
    { id: "google", name: "Google" },
    { id: "apple", name: "Apple" },
    { id: "microsoft", name: "Microsoft" },
    { id: "github", name: "GitHub" },
];

/** Returns what to tell someone who picks a provider that is not connected yet. */
export function unavailableMessage(provider: Provider): string {
    return `Continue with ${provider.name} is not available yet. Use your email for now.`;
}
