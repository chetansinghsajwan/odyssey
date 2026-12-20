import { redirect } from "@sveltejs/kit";

/** The app has no home page of its own: Today is the first stop. */
export function load(): never {
    redirect(307, "/today");
}
