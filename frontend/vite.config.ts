import adapter from "@sveltejs/adapter-static";
import { sveltekit } from "@sveltejs/kit/vite";
import { defineConfig } from "vitest/config";

export default defineConfig({
    plugins: [
        sveltekit({
            compilerOptions: {
                // Force runes mode for the project, except for libraries. Can be removed in svelte 6.
                runes: ({ filename }) =>
                    filename.split(/[/\\]/).includes("node_modules")
                        ? undefined
                        : true,
            },

            // A single-page app: every route falls back to index.html and the browser does the routing.
            // The same build is served on the web and wrapped by the Tauri shell.
            adapter: adapter({ fallback: "index.html" }),
        }),
    ],
    test: {
        include: ["src/**/*.test.ts"],
    },
});
