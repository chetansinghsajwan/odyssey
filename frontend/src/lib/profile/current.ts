import { apiClient } from "../session/current";
import { Avatar } from "./avatar.svelte";

/** The app's one profile picture, the signed-in user's. */
export const avatar = new Avatar(apiClient);
