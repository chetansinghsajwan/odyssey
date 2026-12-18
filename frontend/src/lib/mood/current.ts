import { apiClient } from "../session/current";
import { Mood } from "./mood.svelte";

/** The app's one mood store, which holds the signed-in user's mood log. */
export const mood = new Mood(apiClient);
