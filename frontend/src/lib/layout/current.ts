import { SidebarState } from "./sidebar.svelte.ts";
import { browserSidebarStorage } from "./sidebar-storage.ts";

/** The app's one sidebar choice. */
export const sidebar = new SidebarState(browserSidebarStorage);
