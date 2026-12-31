<script lang="ts" generics="Value extends string">
    import Select from "@odyssey/mochi/components/Select.svelte";

    let {
        label,
        value = $bindable(),
        options,
    }: { label: string; value: Value; options: { value: Value; label: string; color?: number }[] } = $props();

    const isActive = $derived(options[0]?.value !== value);
</script>

<Select variant="chip" caption={label} {options} bind:value active={isActive} />
