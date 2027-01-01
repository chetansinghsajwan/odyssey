# UI style guide

The rules for how Odyssey looks and behaves. Every change to the UI follows them, and [style-guide.md](style-guide.md) covers the code itself. When this file and the code disagree, fix whichever is wrong in the same change.

## 1. Principles

1. **One motif:** the route. A ring on a vertical line marks a stop: a sidebar link, a day of transactions, a task on Today. Everything else stays quiet, so the route reads first.
2. **Calm:** nothing moves on its own, nothing flashes, and the layout stays still while content loads or changes.
3. **Scope speaks:** inside a dialog, panel or form, buttons are icons, because the scope already says what they act on. Outside a scope, buttons keep their words.
4. **Once:** one name per action everywhere it appears, one close button per dialog, one way to do each thing.
5. **Phone first:** the phone layout is the base, and wider screens add to it.

## 2. Tokens

1. **Where:** every color, space, radius, font size, shadow and duration is a custom property in `mochi/src/styles/tokens.css`. A theme overrides the color tokens from `mochi/src/theme/themes.ts`.
2. **Never raw values:** a component never writes a hex color, a px or rem space, or a font size. The one exception is a brand logo, such as the Google mark, which keeps its own colors.
3. **Role names:** tokens are named for what they do (`--text-muted`, `--danger`), never for what they look like.

## 3. Color

1. **Themes:** Matcha is the default, in light and in dark, with an AMOLED black variation the user can pick. Tide, Ink and amber, Forest and Warm paper are built in too, and Settings lists every theme in `themes.ts`. The app follows the device's light or dark setting unless the user picks a theme.
2. **Contrast:** text reaches 4.5:1 against `--bg` and `--surface` in every theme and mode. Icons, rings, field edges and focus rings reach 3:1. Check a new color in every theme before adding it.
3. **Not by color alone:** income has a `+`, expenses a minus, priorities their name, and chart categories a label.
4. **Color scheme:** each mode sets `color-scheme` on `:root`, so scrollbars and native controls match.
5. **Dark mode:** depth comes from a lighter surface, not a shadow.
6. **Categories and projects:** `--c1` to `--c6`. An item's `colorIndex` picks one, so a category or project has the same color in every list and chart.

| Token           | Matcha light | Matcha dark | Use                                                       |
| --------------- | ------------ | ----------- | --------------------------------------------------------- |
| `--bg`          | `#f7f8f5`    | `#121411`   | The page and field backgrounds                            |
| `--surface`     | `#ffffff`    | `#1a1c18`   | Cards, panels, dialogs and rows                           |
| `--text`        | `#1a1f17`    | `#e9ebe5`   | Text and ring outlines                                    |
| `--text-muted`  | `#5f6659`    | `#9da394`   | Secondary text and idle icons                             |
| `--border`      | `#e6e9e1`    | `#2a2d27`   | Every 1px line and the route line                         |
| `--accent`      | `#4a7332`    | `#9cc56f`   | The main action, selection and focus rings                |
| `--accent-text` | `#ffffff`    | `#121411`   | Text and icons on the accent                              |
| `--now`         | `#c2410c`    | `#ff9a5c`   | The present only: the current stop, today, the now marker |
| `--danger`      | `#b3261e`    | `#ff8a80`   | Errors, delete, urgent and high priority, overdue         |
| `--success`     | `#2d7a4b`    | `#7fd9a0`   | Done and income                                           |
| `--warning`     | `#9a5d00`    | `#ffd166`   | Medium priority and warnings                              |
| `--tag`         | `#6a4fb3`    | `#c3a6ff`   | Tags                                                      |

## 4. Type

1. **Font:** Inter, variable and bundled. `--font-body` and `--font-display` both point to it. A component never names a family.
2. **Scale:** `--text-2xs` (12px), `--text-sm` (14px), `--text-md` (16px, the body), `--text-lg` (22px), `--text-xl` (30px), `--text-2xl` (44px) and `--text-3xl` (56px, the phone page title). Nothing outside it.
3. **Root size:** the root stays at the browser default, so the user's own font size setting works.
4. **Weights:** 400, 500 and 600 only. Hierarchy uses size, weight and color together.
5. **Line height:** 1.5 for body text, 1.1 to 1.3 for headings, which also get `letter-spacing: -0.02em`.
6. **Case:** sentence case everywhere. No all caps and no eyebrow labels over headings.
7. **Numbers:** tabular figures for the whole body, so amounts and dates line up.
8. **Line length:** running text has `max-width: 65ch`.
9. **Inputs:** text in an input is at least `--text-md`, so iOS does not zoom on focus.

## 5. Space, shape and depth

1. **Spacing scale:** `--space-1` to `--space-24`, on a 4px base: 4, 8, 12, 16, 24, 32, 48, 64 and 96px.
2. **Gaps, not margins:** space children with `gap` on their flex or grid parent. Related items sit closer than unrelated ones.
3. **Row padding:** list rows use `--row-pad` for their side padding: 12px on a phone, 16px from 48rem.
4. **Radius:** `--radius` (12px) for controls and fields, `--radius-large` (16px) for cards, panels and menus, `--radius-dialog` (28px) for dialogs, `--radius-sheet` (32px) for phone sheets. Pills, dots, avatars and rings are fully round.
5. **Lines:** borders are 1px in `--border`. Rings and route lines are 1.5px.
6. **Shadows:** `--shadow-card` on cards and `--shadow-dialog` on dialogs, in light themes only.
7. **Markers:** a ring or diamond on a route line is positioned from the same padding tokens as its lane, so it stays centered on the line when the spacing changes.

## 6. Responsive layout

1. **Mobile-first:** the base styles are the phone layout, and `@media (min-width: ...)` adds the wider ones. Never start from the wide layout and undo it with `max-width`.
2. **Breakpoints:** `48rem` switches the app between the phone shell and the wide shell. `64rem` is for a page whose two columns would crush each other below it, such as the transactions list beside its side column. Write breakpoints in rem, and add no other without a comment that says why.
3. **Container queries:** a component whose layout depends on the room it gets, such as a row that drops a column, sets `container-type: inline-size` on its own wrapper or on the list it sits in, and switches with `@container (min-width: ...)`. Never set `container-type` on an element that holds anything `position: fixed`, because containment traps fixed children inside it.
4. **No query at all:** a grid that should reflow uses `repeat(auto-fill, minmax(min(100%, Xrem), 1fr))`. For at most two columns, use `minmax(max(min(100%, Xrem), (100% - gap) / 2), 1fr)`. A row of fields uses `flex-wrap` with a minimum basis, so the fields stack when they do not fit.
5. **Input, not width:** hover styles sit in `@media (hover: hover)` and touch sizes in `@media (pointer: coarse)`. A keyboard hint shows only with `(hover: hover) and (pointer: fine)`.
6. **Phone-only styles:** when the phone layout restyles another component's elements, a wide-first undo would have to repeat that component's styles. Only there, write a `@media (width < 48rem)` block and say why in a comment.
7. **Source order:** the visual order follows the markup. Use `order` or `row-reverse` only on things that cannot take focus.
8. **Full height:** use `100dvh`, never `100vh`.
9. **No sideways scroll:** no page scrolls sideways at any width from 320px. A wide table scrolls inside its own wrapper.
10. **Fixed structure:** panels, columns and toolbars take a fixed amount of space and scroll inside, so the layout does not jump as content changes. Cards, chips and rows size to their content.

## 7. Shell and navigation

1. **Wide shell:** a 13rem sidebar beside the page. The sidebar is the route: a ring per page on a vertical line, the current one filled in `--now`. A `<` button in its header hides it and a `>` button at the page's top left shows it again. The choice is kept on the device.
2. **Phone shell:** a top bar with a round menu button, and a bottom bar with at most four icon tabs: Today, Tasks, Time and Money. A soft pill slides behind the current tab, and the tab names stay for screen readers. Never add a fifth tab.
3. **Drawer:** on a phone the sidebar is a drawer for the pages the tabs do not cover. It slides in over a scrim and closes on the scrim, its close button, Escape and every navigation.
4. **Page header:** the title, the switch between the page's views, then its actions. On a wide screen it sticks to the top. On a phone the title is a large centered band with today's date that scrolls away, and the page passes its top-bar buttons as `phoneTools`: round icon buttons (`<Button round icon=...>`), never text buttons with hidden words. A task sheet's header uses round icon buttons too.
5. **Main action:** one filled button with an icon and words per page, such as Add task. On a phone it is the filled round button in the top bar.
6. **Detail:** a task or transaction opens in a panel beside the list on a wide screen, and in a full-screen sheet on a phone.
7. **Today:** the first page after signing in. One vertical line, the day's tasks on its left and the day's money on its right, around the now marker. On a phone the line runs down the left, with the tasks and then the money beside it.

## 8. Components

### 8.1 Buttons

1. **One component:** every standard button is Mochi's `Button`. A plain `<button>` is only for a control with a look of its own, such as a tab, a chip or a checkbox ring, and it styles itself.
2. **With words:** the default `Button` is filled, for the main action. `kind="quiet"` is a secondary action, `kind="danger"` a destructive one and `kind="link"` an underlined one inside text. `small` fits rows, notices and toolbars, and `wide` fills a form.
3. **Icon only:** `<Button icon={X} label="Close" />`, inside a dialog, panel, form, row or inline editor. `kind="primary"` confirms or saves, `kind="danger"` deletes, and the default (quiet) cancels, closes, edits or adds. `small` draws a 16px icon instead of 20px.
4. **Bits UI triggers:** a trigger that renders its own button, such as `AlertDialog.Action`, renders a `Button` through its `child` snippet.
5. **Icons:** Lucide, imported one by one from `@lucide/svelte/icons/<name>`. A check confirms, an X closes, a pencil edits, a trash can deletes and a plus adds.
6. **Names:** every icon-only button has a `label`, which is both its accessible name and its tooltip, with its shortcut after it, such as "Create task (Ctrl+Enter)".
7. **States:** every control has default, hover, focus-visible, active and disabled states. Every pressed button, plain ones included, swells and wobbles back on release, from `wobblePresses` in `mochi/src/press.ts`. Disabled is 60% opacity with `cursor: not-allowed`, and a tooltip or a line beside it says why when that is not obvious.

### 8.2 Fields

1. **Text:** `.field`, a muted label above a filled input with a 1px edge. Focus draws the edge and an outline in the accent.
2. **Choices:** `Select` (Bits UI) in three sizes: `field` fills a form row, `compact` sits in a toolbar, and `chip` is a small captioned pill for filters and bulk bars. Tags use `TagPicker`, and dates use `DatePicker` and `DateTimePicker`.
3. **Checkboxes:** a ring that fills with the accent and shows a tick. Never a native square box.
4. **Errors:** in `--danger`, with `role="alert"`, under the field they belong to. They say what went wrong and how to fix it. Only a form-wide error sits under the form.

### 8.3 Lists and data

1. **Timelines:** transactions group by day, each day a ring on the line with its total. The line runs unbroken from day to day. Amounts are right-aligned, and income is green with a `+`.
2. **Task list:** on a wide screen a table with a column per detail, which scrolls sideways inside its wrapper when narrow. On a phone a flat row: a circle, the title, a small due date under it and a priority flag.
3. **Board:** a column has a 2px rule on top and no box. Cards are surface-colored with a 1px border.
4. **Badges:** pills with a 1px border that keep their words. A project badge shows its color dot and name.
5. **Bulk selection:** Ctrl or Cmd-click picks a row and shift-click a range. On touch, holding a row picks it. A bar at the bottom shows the count and the changes as chips, and Escape clears.

### 8.4 Data states

1. **Loading:** a skeleton in the shape of the content, shown only after 300ms, so fast loads do not flash.
2. **Empty:** says what is missing and how to add it.
3. **Error:** says what failed and offers "Try again".
4. **No jumps:** space for a spinner, an error line or a badge is reserved, so a state change does not move the layout.

### 8.5 Popups

1. **From Bits UI:** every popup, so focus trapping, Escape, outside clicks, scroll lock and layering are not written by hand.
2. **Dialogs:** `Dialog`, centered on a wide screen and a bottom sheet on a phone. A form in a dialog starts with a `DialogHeader`: round icon buttons, close on the left, and delete (in a menu) and save on the right. Close turns red and asks before throwing changes away, and save stays disabled until something changed. Ctrl+Enter saves, and only the fields scroll.
3. **Veil:** one for every popup, the global `.scrim`: `--bg` at 45%.
4. **Confirm:** `ask()` from `@odyssey/mochi/confirm/current.ts`, never the native `confirm()`.
5. **Menus:** `ContextMenu`, `Select` and `CommandPalette`. No new hand-built popups.

## 9. Motion

1. **Only on an action:** opening, closing, moving, collapsing, ticking and filling animate. Pages and sections do not animate in, and cards have no hover effects. The exception is Today, whose line draws down once per visit.
2. **Easing:** `var(--ease)` (expo in and out) everywhere, with `var(--motion)` (150ms) for color, `var(--slide)` (160ms) for movement and `var(--glide)` (260ms) for the tab pill. A phone sheet uses `var(--sheet)` (320ms, ease out), since a full-height move on expo looks like a jump. Never `linear` or plain `ease`.
3. **Properties:** only `transform` and `opacity`. The exception is `SlideHighlight`, which moves its edges so its round ends do not stretch.
4. **Svelte:** use `panel`, `arrive`, `collapse`, `period`, `leave` and `shift` from `@odyssey/mochi/motion.ts`, and `ms()` for any other duration.
5. **Reduced motion:** `prefers-reduced-motion: reduce` turns every transition and animation off, and `ms()` returns 0.
6. **Dragging:** the dragged item follows the pointer with no easing. Only what happens after the drop animates.

## 10. Accessibility

1. **Native elements:** `button` for actions, `a href` for navigation, a `label` for every input, lists for lists and tables for tables. No click handler on a `div`.
2. **Structure:** one `h1` per page, headings in order with none skipped, and the landmarks `header`, `nav` and `main`.
3. **Focus:** a 2px accent outline, offset 2px, on `:focus-visible`. Never removed without a replacement.
4. **Keyboard:** everything works with the keyboard alone, in visual order, with no positive `tabindex`. N adds an item on the task and finance pages, Escape closes or clears, Ctrl+Enter confirms, and Enter opens a row.
5. **Targets:** at least 24px, and 44px (2.75rem) on a coarse pointer. Every Ctrl or shift-click feature has a touch alternative.
6. **Names:** every icon-only control has an accessible name, and every dialog a title.
7. **Zoom:** never block pinch zoom.

## 11. Writing

1. **Plain verbs:** buttons say what happens, such as "Create task", not "Submit".
2. **One name:** an action keeps its name everywhere, and its message matches: Delete task, then Deleted.
3. **Errors:** what went wrong and how to fix it, with no apology.
4. **No decoration:** no emoji, no exclamation marks and no filler such as "Please" or "Oops".

## 12. Money and dates

1. **Own currency:** an amount shows in its own currency and is never converted. INR uses lakh grouping and a space after the sign, such as `₹ 1,85,000.00`. Other currencies take their sign and decimals from `Intl`, with no space after a symbol (`$1,234.56`) and a space after a letter code (`CHF 123.45`). Negative amounts use a true minus.
2. **Workspace currency:** new accounts and budgets start in it, and totals and charts count only it, since amounts in different currencies cannot be added.
3. **Typing:** an amount field accepts only the decimals its currency has. Nothing is rounded.
4. **Dates and times:** days read like `Wed 16 Dec`, and times use 24 hours, such as `14:30`.

## 13. Checking a change

1. **Widths:** 320, 375, 768, 1024 and 1280px, and a phone in landscape. Nothing is cut off, overlaps or scrolls sideways.
2. **Zoom:** 200% browser zoom and a 20px browser font size.
3. **Long text:** a long name, a long word and a string about 40% longer than the English one.
4. **Themes:** at least one light and one dark theme.
5. **Input:** a mouse, a touch screen and the keyboard alone.
