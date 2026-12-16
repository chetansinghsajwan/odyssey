<script lang="ts">
    import Select from "../Select.svelte";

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
