import { createApiClient } from "../api/client";
import { apiBaseUrl } from "../config";
import { Session } from "./session.svelte";
import { browserTokenStorage } from "./storage";

/** The app's one session. Components import it to read who is signed in. */
export const session = new Session(
    createApiClient(apiBaseUrl()),
    browserTokenStorage,
);
