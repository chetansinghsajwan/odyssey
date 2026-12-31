import type { Component } from "svelte";

/** The icon of a menu item: a Lucide icon component. */
export type MenuIcon = Component<{ size?: number; "aria-hidden"?: "true" }>;

/** One entry of a context menu. */
export type MenuItem =
    | {
          type: "item";

          /** What the item does, in words. */
          label: string;
          icon?: MenuIcon;

          /** Draws the item in the danger color, for a delete. */
          danger?: boolean;

          /** Shows a tick, and makes the item a toggle: a picked status or a tag the task has. */
          checked?: boolean;
          disabled?: boolean;

          /** Runs when the user picks the item. The menu is already closed. */
          onselect: () => void | Promise<void>;
      }
    | { type: "separator" }
    | {
          /** A caption over the items below it. */
          type: "heading";
          label: string;
      };
