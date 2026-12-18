import { apiClient } from "../session/current";
import { Habits } from "./habits.svelte";

/** The app's one habits store, which holds the signed-in user's habits. */
export const habits = new Habits(apiClient);
