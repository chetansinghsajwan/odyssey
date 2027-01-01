import type { Client } from "openapi-fetch";
import { unreachableMessage } from "../api/errors";
import { failureMessage, type Outcome, sendEmpty } from "../api/request";
import type { paths } from "../api/schema";
import { log } from "../log/current";

/** The largest picture the server accepts, 2 MB. */
export const maxAvatarBytes = 2 * 1024 * 1024;

/** The file types a picture can have, for a file input's `accept`. */
export const avatarAccept = "image/jpeg,image/png";

/** Returns why a file cannot be a profile picture, or null when it can. */
export function avatarProblem(file: File): string | null {
    if (file.type !== "image/jpeg" && file.type !== "image/png") {
        return "The picture must be a JPEG or PNG file.";
    }

    return file.size > maxAvatarBytes
        ? "The picture is larger than 2 MB."
        : null;
}

/**
 * The signed-in user's profile picture. The picture is fetched with the session's bearer token
 * and shown from an object URL, so the token never goes into a URL.
 */
export class Avatar {
    /** The object URL of the picture, or null when the user has none or it is not loaded. */
    url = $state<string | null>(null);

    /** The API client that requests go through. */
    readonly #client: Client<paths>;

    /** True once the picture was asked for, so it is fetched once per sign-in. */
    #isLoaded = false;

    constructor(client: Client<paths>) {
        this.#client = client;
    }

    /** Fetches the picture, once. A user with no picture leaves `url` null. */
    async load(): Promise<void> {
        if (this.#isLoaded) {
            return;
        }

        this.#isLoaded = true;

        try {
            const { data, response } = await this.#client.GET("/me/avatar", {
                parseAs: "blob",
            });

            if (response.ok && data instanceof Blob) {
                this.#show(data);
            }
        } catch (error) {
            // The initials stand in for the picture, so a failed fetch only costs the picture.
            log.error("the profile picture could not be fetched", error);
            this.#isLoaded = false;
        }
    }

    /** Uploads a picture, replacing the one the user has, and shows it. */
    async upload(file: File): Promise<Outcome<null>> {
        const problem = avatarProblem(file);
        if (problem) {
            return { ok: false, message: problem };
        }

        try {
            const { error, response } = await this.#client.PUT("/me/avatar", {
                // The generated type says string for a binary body, and a File is sent as it is.
                body: file as unknown as string,
                bodySerializer: (body) => body as BodyInit,
                headers: { "Content-Type": "application/octet-stream" },
            });

            if (!response.ok) {
                return {
                    ok: false,
                    message: error?.message ?? failureMessage(response),
                    status: response.status,
                };
            }
        } catch (error) {
            log.error("the profile picture could not be uploaded", error);

            return { ok: false, message: unreachableMessage };
        }

        this.#show(file);
        this.#isLoaded = true;

        return { ok: true, data: null };
    }

    /** Removes the user's picture. */
    async remove(): Promise<Outcome<null>> {
        const answer = await sendEmpty(() => this.#client.DELETE("/me/avatar"));

        if (answer.ok) {
            this.#show(null);
        }

        return answer;
    }

    /** Forgets the picture, such as on sign-out. */
    reset(): void {
        this.#show(null);
        this.#isLoaded = false;
    }

    /** Shows a new picture, or none, and frees the object URL of the last one. */
    #show(picture: Blob | null): void {
        if (this.url !== null) {
            URL.revokeObjectURL(this.url);
        }

        this.url = picture === null ? null : URL.createObjectURL(picture);
    }
}
