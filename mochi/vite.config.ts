import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vitest/config";

export default defineConfig({
    // Runes mode for Mochi's own files, as in the app.
    plugins: [svelte({ compilerOptions: { runes: true } })],
    test: {
        include: ["src/**/*.test.ts"],
    },
});
