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
    server: {
        // In development the app calls /api and the dev server forwards it to the backend, so the
        // browser sees one origin and needs no CORS setup.
        proxy: {
            "/api": {
                target: "http://localhost:8080",
                rewrite: (path) => path.replace(/^\/api/, ""),
            },
        },
    },
    test: {
        include: ["src/**/*.test.ts"],
    },
});
