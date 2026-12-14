<script lang="ts">
    import { categoryIcon } from "./category-icons";

    let { name, color, size = 32 }: { name: string; color: string; size?: number } = $props();

    const Icon = $derived(categoryIcon(name));
</script>

<span
    class="badge"
    style:--badge-color={color}
    style:width="{size}px"
    style:height="{size}px"
    aria-hidden="true"
>
    <Icon size={Math.round(size / 2)} />
</span>

<style>
    .badge {
        display: inline-flex;
        flex: none;
        align-items: center;
        justify-content: center;
        border-radius: var(--radius);
        background: color-mix(in srgb, var(--badge-color) 18%, transparent);
        color: var(--badge-color);
    }
</style>
