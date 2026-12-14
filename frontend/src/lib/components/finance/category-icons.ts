import Banknote from "@lucide/svelte/icons/banknote";
import Bus from "@lucide/svelte/icons/bus";
import Film from "@lucide/svelte/icons/film";
import Gift from "@lucide/svelte/icons/gift";
import GraduationCap from "@lucide/svelte/icons/graduation-cap";
import HeartPulse from "@lucide/svelte/icons/heart-pulse";
import House from "@lucide/svelte/icons/house";
import ShoppingBag from "@lucide/svelte/icons/shopping-bag";
import ShoppingCart from "@lucide/svelte/icons/shopping-cart";
import Tag from "@lucide/svelte/icons/tag";
import Utensils from "@lucide/svelte/icons/utensils";
import Zap from "@lucide/svelte/icons/zap";
import type { Component } from "svelte";

/** The words in a category name that pick its icon, tried in order. */
const iconsByKeyword: { pattern: RegExp; icon: Component }[] = [
    { pattern: /grocer|supermarket|vegetable/i, icon: ShoppingCart },
    {
        pattern: /food|drink|dining|restaurant|cafe|coffee|eat/i,
        icon: Utensils,
    },
    { pattern: /hous|rent|home|mortgage|maintenance/i, icon: House },
    {
        pattern: /transport|travel|fuel|petrol|taxi|cab|bus|metro|commute/i,
        icon: Bus,
    },
    { pattern: /entertain|movie|film|fun|leisure|game/i, icon: Film },
    { pattern: /bill|utilit|electric|internet|phone|recharge/i, icon: Zap },
    { pattern: /income|salary|pay|wage|bonus/i, icon: Banknote },
    { pattern: /health|medic|pharm|doctor|fitness/i, icon: HeartPulse },
    { pattern: /shop|cloth|apparel/i, icon: ShoppingBag },
    { pattern: /educat|school|course|book|learn/i, icon: GraduationCap },
    { pattern: /gift|donat|charity/i, icon: Gift },
];

/**
 * Picks the icon for a category badge from its name, because a category has a color but no icon
 * of its own. A name with no known word gets a plain tag.
 */
export function categoryIcon(name: string): Component {
    return (
        iconsByKeyword.find((entry) => entry.pattern.test(name))?.icon ?? Tag
    );
}
