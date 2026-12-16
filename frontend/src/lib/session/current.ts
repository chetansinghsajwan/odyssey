import { createApiClient } from "../api/client";
import { Board } from "../board/board.svelte";
import { apiBaseUrl } from "../config";
import { Session } from "./session.svelte";
import { browserTokenStorage } from "./storage";
import { endOnUnauthorized } from "./unauthorized";

/** The API client the app uses. It sends the session token with every request. */
export const apiClient = createApiClient(apiBaseUrl());

/** The app's one session. Components import it to read who is signed in. */
export const session = new Session(apiClient, browserTokenStorage);

/** The app's one board, which holds the signed-in user's workspace. */
export const board = new Board(apiClient);

apiClient.use({
    onRequest({ request }) {
        const token = session.token;

        if (token !== null && !request.headers.has("Authorization")) {
            request.headers.set("Authorization", `Bearer ${token}`);
        }

        return request;
    },
});

apiClient.use(endOnUnauthorized(session));
