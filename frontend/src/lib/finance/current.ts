import { apiClient } from "../session/current";
import { Finance } from "./finance.svelte";

/** The app's one finance store, which holds the signed-in user's finance data. */
export const finance = new Finance(apiClient);
