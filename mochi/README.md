# Mochi

Odyssey's UI library: the Svelte components, themes, motion and global styles the app is built from. It follows [the UI style guide](../docs/ui-style-guide.md).

The app imports it by path, for example `@odyssey/mochi/components/Modal.svelte`, and loads the global styles with `@import "@odyssey/mochi/styles/index.css"`. Mochi knows nothing of the app: anything app-specific, such as the logger, is passed in.

```sh
task test-mochi       # the tests
cd mochi && bun run check  # svelte-check
```
