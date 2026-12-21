import { apiClient } from "../session/current";
import { Time } from "./time.svelte";

/** The app's one time store, which holds the signed-in user's tracked time. */
export const time = new Time(apiClient);
