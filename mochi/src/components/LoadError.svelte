<script lang="ts">
    /** A failed load: what went wrong, and a button that loads again. */
    let { message, retry }: { message: string | null; retry: () => unknown } = $props();
</script>

<div class="card">
    <p class="form-error" role="alert">{message ?? "This did not load. Check your connection and try again."}</p>
    <button type="button" onclick={retry}>Try again</button>
</div>
