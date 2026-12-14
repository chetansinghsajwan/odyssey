import createClient from "openapi-fetch";
import type { paths } from "./schema";

/**
 * Creates a typed client for the Odyssey REST API. The paths and bodies come from the OpenAPI
 * spec through `schema.d.ts`, so a change to the API breaks the build here.
 *
 * The base URL is a parameter because the web app and the Tauri apps reach the server at
 * different addresses, and a wrong guess would fail silently. A test passes its own `fetchFn`.
 */
export function createApiClient(baseUrl: string, fetchFn?: typeof fetch) {
    return createClient<paths>({ baseUrl, fetch: fetchFn });
}
