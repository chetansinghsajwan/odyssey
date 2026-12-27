import { redirect } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

/** The area has no page of its own: its first view is the board, and on a phone the list. */
export const load: PageLoad = ({ url }) => {
    const isPhone = window.matchMedia("(max-width: 48rem)").matches;

    redirect(307, `/tasks/${isPhone ? "list" : "board"}${url.search}`);
};
