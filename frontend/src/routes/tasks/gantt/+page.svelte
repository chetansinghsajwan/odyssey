<script lang="ts">
    import GanttChart from "#lib/components/gantt/GanttChart.svelte";
    import GanttLegend from "#lib/components/gantt/GanttLegend.svelte";
    import GanttToolbar from "#lib/components/gantt/GanttToolbar.svelte";

    let chart = $state<GanttChart>();
</script>

<svelte:head>
    <title>Gantt - Odyssey</title>
</svelte:head>

<GanttToolbar ontoday={() => chart?.scrollToToday()} />
<GanttChart bind:this={chart} />
<GanttLegend />
