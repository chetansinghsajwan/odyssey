<script lang="ts">
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import Select from "#lib/components/Select.svelte";
    import { taskViews } from "#lib/tasks/views.ts";
</script>

<!-- The phone's switch between the views. It keeps the search and the open task, like the tabs do. -->
<Select
    variant="compact"
    label="Task view"
    options={taskViews}
    value={page.url.pathname}
    onchange={(value) => void goto(`${value}${page.url.search}`)}
/>
