import { apiClient } from "../session/current";
import { Projects } from "./projects.svelte";

/** The app's one projects store, which holds the signed-in user's projects. */
export const projects = new Projects(apiClient);
