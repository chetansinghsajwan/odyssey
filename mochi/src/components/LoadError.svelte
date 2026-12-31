<script lang="ts">
    import Button from "./Button.svelte";
    /** A failed load: what went wrong, and a button that loads again. */
    let { message, retry }: { message: string | null; retry: () => unknown } = $props();
</script>

<div class="card">
    <p class="form-error" role="alert">{message ?? "This did not load. Check your connection and try again."}</p>
    <Button onclick={retry}>Try again</Button>
</div>
