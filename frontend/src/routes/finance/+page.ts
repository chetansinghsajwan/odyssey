import { redirect } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

/** The area has no page of its own: its first view is `/finance/transactions`. */
export const load: PageLoad = ({ url }) => {
    redirect(307, `/finance/transactions${url.search}`);
};
