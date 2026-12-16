import type { Client } from "openapi-fetch";
import { unreachableMessage } from "../api/errors";
import type { components, paths } from "../api/schema";
import type { TokenStorage } from "./storage";

/** A person with an account, as the API returns them. */
export type User = components["schemas"]["User"];

/** The result of a sign-up or sign-in request, before it is turned into session state. */
type AuthResult = {
    data?: components["schemas"]["Session"];
    error?: components["schemas"]["Error"];
};

/**
 * Where the session is:
 * - `loading`: the app is checking a stored token.
 * - `signed-out`: nobody is signed in.
 * - `signed-in`: `user` is set.
 * - `unreachable`: the server could not be asked, so it is not known whether the token is good.
 */
export type SessionStatus =
    | "loading"
    | "signed-out"
    | "signed-in"
    | "unreachable";

/** Builds the Authorization header for a session token. */
function bearer(token: string) {
    return { Authorization: `Bearer ${token}` };
}

/**
 * The signed-in state of the app: who the user is and the token that proves it. Components read
 * `status` and `user`, and call the methods to sign up, sign in and sign out.
 */
export class Session {
    /** The signed-in user, or null when nobody is signed in. */
    user = $state<User | null>(null);

    /** Where the session is, see SessionStatus. */
    status = $state<SessionStatus>("loading");

    /** The API client that requests go through. */
    readonly #client: Client<paths>;

    /** Where the token is kept between visits. */
    readonly #storage: TokenStorage;

    /** The current session token, or null when nobody is signed in. */
    #token: string | null = null;

    /** Creates a session that talks to the API through the client and keeps its token in storage. */
    constructor(client: Client<paths>, storage: TokenStorage) {
        this.#client = client;
        this.#storage = storage;
    }

    /** The current session token, which the API client sends with every request, or null. */
    get token(): string | null {
        return this.#token;
    }

    /**
     * Checks the stored token with the server, once when the app starts. A token the server
     * rejects is removed, and an unreachable server leaves the status as `unreachable` so the
     * stored token is kept for the next try.
     */
    async restore(): Promise<void> {
        this.status = "loading";

        const token = this.#storage.load();
        if (token === null) {
            this.status = "signed-out";

            return;
        }

        try {
            const { data, response } = await this.#client.GET("/me", {
                headers: bearer(token),
            });

            if (data) {
                this.#start(token, data);

                return;
            }

            if (response.status === 401) {
                this.#storage.clear();
                this.status = "signed-out";

                return;
            }

            throw new Error(`GET /me answered ${response.status}`);
        } catch (error) {
            console.error("could not restore the session", error);
            this.status = "unreachable";
        }
    }

    /**
     * Creates an account and signs in. The browser's time zone becomes the zone of the user's
     * personal workspace, which its working week is written in. It returns null on success, or the
     * message to show the user when it fails.
     */
    signUp(
        email: string,
        password: string,
        displayName: string,
    ): Promise<string | null> {
        const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone;

        return this.#submit(() =>
            this.#client.POST("/auth/sign-up", {
                body: { email, password, displayName, timeZone },
            }),
        );
    }

    /** Signs in. It returns null on success, or the message to show the user when it fails. */
    signIn(email: string, password: string): Promise<string | null> {
        return this.#submit(() =>
            this.#client.POST("/auth/sign-in", { body: { email, password } }),
        );
    }

    /**
     * Signs out. The app forgets the user first, so the button always works, even offline. When
     * the server cannot be told, its copy of the session stays valid until it expires, and the
     * failure is logged.
     */
    async signOut(): Promise<void> {
        const token = this.#token;

        this.#end();

        if (token === null) {
            return;
        }

        try {
            await this.#client.POST("/auth/sign-out", {
                headers: bearer(token),
            });
        } catch (error) {
            console.error(
                "could not tell the server about the sign-out",
                error,
            );
        }
    }

    /**
     * Ends the session after the server refused the token it was sent. It does nothing when that
     * token is no longer the current one, such as a late answer for a user who signed out and in.
     */
    expire(token: string): void {
        if (this.#token === token) {
            this.#end();
        }
    }

    /** Sends a sign-up or sign-in request and turns the answer into session state. */
    async #submit(request: () => Promise<AuthResult>): Promise<string | null> {
        try {
            const { data, error } = await request();

            if (data) {
                this.#storage.save(data.token);
                this.#start(data.token, data.user);

                return null;
            }

            return error?.message ?? "Something went wrong. Try again.";
        } catch (error) {
            console.error("the request failed", error);

            return unreachableMessage;
        }
    }

    /** Records a signed-in user. */
    #start(token: string, user: User): void {
        this.#token = token;
        this.user = user;
        this.status = "signed-in";
    }

    /** Forgets the signed-in user and the stored token. */
    #end(): void {
        this.#token = null;
        this.user = null;
        this.status = "signed-out";
        this.#storage.clear();
    }
}
