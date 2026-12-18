import { apiClient } from "../session/current";
import { Notes } from "./notes.svelte";

/** The app's one notes store, which holds the signed-in user's notes. */
export const notes = new Notes(apiClient);
