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

            // The build is static, so SvelteKit writes this policy into index.html as a <meta> tag
            // and adds the hash of its own inline start-up script. The API address is only known
            // at run time, hence https: and localhost in connect-src. Svelte's transitions set
            // style attributes, which need 'unsafe-inline'.
            csp: {
                mode: "hash",
                directives: {
                    "default-src": ["self"],
                    "connect-src": ["self", "https:", "http://localhost:*"],
                    "style-src": ["self", "unsafe-inline"],
                    "img-src": ["self", "data:", "blob:"],
                    "font-src": ["self", "data:"],
                },
            },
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
