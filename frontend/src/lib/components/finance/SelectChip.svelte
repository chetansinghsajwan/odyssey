<script lang="ts">
    import Select from "@odyssey/mochi/components/Select.svelte";

    let {
        label,
        value,
        options,
        onchange,
    }: {
        label: string;
        value: string;
        options: { value: string; label: string }[];
        onchange: (value: string) => void;
    } = $props();
</script>

<Select variant="chip" caption={label} {options} {value} {onchange} />
