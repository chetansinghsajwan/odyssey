# UI style guide

How Odyssey looks and behaves. `design.md` records what the owner decided, `style-guide.md` covers code style, and this file is the source of truth for the visual and interaction rules that a change to the UI must follow. If a rule here and the code disagree, fix whichever is wrong in the same change.

## 1. Principles

1. **One bold idea:** the route. A ring on a line marks a stop: a sidebar link, a day of transactions, a group of tasks, a task in the list. Everything else stays quiet.
2. **Scope gives context:** inside a dialog, panel or form the buttons are icons, because the scope says what they act on. Outside a scope the words stay.
3. **Say it once:** one close button per dialog, one name per action in every place it appears, one way to do each thing.
4. **Soft and rounded:** filled fields instead of outlined ones, round corners, and a soft shadow only on cards and dialogs. Depth comes from the page, surface and border tokens.
5. **Fast and calm:** motion answers an action, eases in and out and takes under 250ms, except the phone sheet. Nothing moves on its own.

## 2. Color

1. **Tokens only:** never write a color in a component or in `app.css` outside the token block. Use the tokens below. The only exception is a provider logo, such as the Google mark, which keeps its brand colors.
2. **Themes:** a theme is one entry in `frontend/src/lib/theme/themes.ts` and appears in Settings by itself. The app follows the device's light or dark setting. Tide is the default, in light and in dark (deep water). Ink and amber, Forest and Warm paper are built in too.
3. **Text contrast:** text must reach 4.5:1 against the page and surface colors in every theme, in both modes. Check a new color before adding it.
4. **Non-text contrast:** icons, rings, focus rings and the edge of a field reach 3:1 against what is around them.
5. **Not by color alone:** color never carries meaning by itself. Income has a `+` and expenses a minus, badges keep their words, and chart categories have labels.
6. **Color scheme:** each mode sets `color-scheme` (`light` or `dark`) on `:root`, so scrollbars and native controls follow the theme.
7. **Role names:** tokens are named for their role, never for their color.
8. **Categories:** `--c1` to `--c6` are the six category colors. A category's `colorIndex` picks one, so it has the same color in every chart.

| Token           | Tide light | Tide dark | Use                                                                   |
| --------------- | ---------- | --------- | --------------------------------------------------------------------- |
| `--bg`          | `#e9efec`  | `#0a1f27` | The page and the input backgrounds                                    |
| `--surface`     | `#f8faf9`  | `#12313c` | Panels, dialogs, rows and the sidebar bar on phones                   |
| `--text`        | `#0c2b35`  | `#e4eeec` | Text and the outline of rings                                         |
| `--text-muted`  | `#4f6b6f`  | `#93aeb0` | Secondary text and idle icons                                         |
| `--border`      | `#cbd8d4`  | `#234652` | Every 1px line                                                        |
| `--accent`      | `#145f5e`  | `#5cc8c0` | Confirm buttons, the selected toggle, focus rings and selection       |
| `--accent-text` | `#ffffff`  | `#06232a` | Text and icons on the accent color                                    |
| `--now`         | `#b8430f`  | `#ff7a45` | The present and nothing else: the current stop, today, the now marker |
| `--danger`      | `#b3261e`  | `#ff8a80` | Errors, delete, urgent and high priority, overdue                     |
| `--success`     | `#2d7a4b`  | `#7fd9a0` | Done, income                                                          |
| `--warning`     | `#9a5d00`  | `#ffd166` | Medium priority and warnings                                          |
| `--tag`         | `#6a4fb3`  | `#c3a6ff` | Tags                                                                  |

## 3. Type

1. **One font:** Inter, variable and bundled, imported once in `routes/+layout.svelte`. Both `var(--font-display)` and `var(--font-body)` point to it, and headings get `letter-spacing: -0.02em`. Never name another family in a component.
2. **Scale:** sizes come from `--text-2xs` (12px), `--text-sm` (14px), `--text-md` (16px, the body), `--text-lg` (22px), `--text-xl` (30px) and `--text-2xl` (44px). Never write a rem or px size in a component.
3. **Line height and weight:** body text has a line height of 1.5 and headings 1.1 to 1.3. Use at most three weights: 400, 500 and 600.
4. **Case:** labels, headings and buttons are in sentence case, never all caps. Do not put an eyebrow label above a heading.
5. **Numbers:** `font-variant-numeric: tabular-nums` is on for the whole body, so columns of amounts and dates line up.
6. **Lines:** running text has `max-width: 65ch`.
7. **Inputs:** the text in an input is at least `--text-md`, so iOS does not zoom in on focus.

## 4. Shape and space

1. **Radius:** 12px (`--radius`) for controls and fields, 16px (`--radius-large`) for cards, panels and menus, 28px (`--radius-dialog`) for dialogs and 32px (`--radius-sheet`) for phone sheets. Pills, dots, avatars, rings and header icon buttons are fully round.
2. **Borders:** 1px in `--border`. A ring or a route line is 1.5px.
3. **Shadows:** only `--shadow-card` on cards and `--shadow-dialog` on dialogs, and only in light mode. In dark mode a lighter surface shows depth instead. A selected row gets a 3px bar drawn with a pseudo-element, and a focus ring on a field is an `outline`.
4. **Spacing:** every gap, padding and margin comes from the 4px scale `4, 8, 12, 16, 24, 32, 48, 64, 96`, as tokens. Space items with `gap` on the flex or grid parent, not with margins on the children. Related items sit closer than unrelated ones.
5. **Page padding:** 1.5rem top and bottom and 2rem at the sides, with room under the content for the phone bar.
6. **Breakpoint:** one, at `48rem`. Below it the layout is the phone layout. Write the phone layout first and add the wide one with `@media (min-width: 48rem)`.
7. **Components:** a component that changes its own layout fits the slot it lands in, with `flex-wrap` (as the date and time row does) or a container query, never a media query.
8. **Full height:** a full-height screen uses `100dvh`, never `100vh`.

## 5. Layout and navigation

1. **Shell:** on a wide screen a 13rem sidebar on the left and the page to its right. The sidebar is a route: a ring per page on a vertical line, with the current page filled in `--now`.
2. **Hide and show:** a `<` button in the sidebar header hides it, and a `>` button at the top left of the page shows it again. The choice is kept on the device.
3. **Phone bar:** below the breakpoint the bottom bar has at most four tabs (Today, Tasks, Time and Money) as icons, with no labels and no border. Tasks uses Lucide `check-check`. A soft pill (9% of `--text`) slides behind the current one. The names stay in the markup for screen readers. Never add a fifth tab.
4. **Phone drawer:** every other page is in the sidebar, which becomes a drawer on a phone. A round menu button at the left of a 4.25rem top bar opens it. It slides in from the left over a scrim, and closes on the scrim, its close button, Escape and every navigation. Its open state is not stored. The page's own buttons sit at the right of the top bar as round icons, and the page fades out under the bar.
5. **Phone page title:** under the top bar, each page shows its name centered at 44px in regular weight, with today's date under it, in a 10rem band that scrolls away with the page.
6. **Page header:** the title, then the switch between the views of the page, then the page's actions. On a wide screen it stays at the top while the page scrolls under it. The one page-level action is a filled `button` with an icon and words, such as Add task. On a phone it is a round icon-only button at the right of the top bar.
7. **Side panel:** a task or transaction opens in a panel beside the list on a wide screen and in a full-screen sheet on a phone.
8. **Dialog:** a title and one close button at the top, the fields, and a footer with the confirm button. Pressing Escape closes it, and Ctrl+Enter confirms.
9. **Landing page:** Today is the first page after signing in. One vertical line, the day's tasks on its left and the day's money on its right, around the orange now marker.
10. **Fixed space:** a structural element, such as a panel, a column or a toolbar, covers a fixed amount of space and does not grow or shrink with its content, so the layout stays put while the content changes. The side panel is always as tall as the room under the header, and its body scrolls. Content-sized is for the small things inside, such as cards, chips and rows.
11. **Tasks on a phone:** the top bar holds search, filters, the view switch (a menu, list by default) and add as round buttons. The filters, and on the list group by and sort by, fold under the filters button. A list row is flat: a circle, the title, a small due date under it, and a priority flag at the end. Tags, assignee, project, counts, start date and hours are left to the task panel.

## 6. Components

### 6.1 Buttons

1. **Words:** a filled `button` (no class) for a page-level action, `button.quiet` for a secondary one and `button.danger` for a destructive one. A button with a class of its own has its own look. Sign-in and sign-up buttons, "Try again" and "Today" keep their words.
2. **Icons:** inside a dialog, panel, form or inline editor use `IconButton`, a 20px icon in a 2.25rem square. `kind="primary"` is filled with the accent and is for confirm and save, `kind="danger"` is outlined in red and is for delete, and the default is outlined and is for cancel, close, edit, add and skip.
3. **Icons used:** a check confirms and saves, an X cancels and closes, a pencil edits, a trash can deletes, a plus adds and a skip arrow skips. All come from Lucide, imported one by one from `@lucide/svelte/icons/<name>`.
4. **Name:** every `IconButton` has a `label`, which is both the accessible name and the tooltip, with the shortcut after it, such as "Create task (Ctrl+Enter)".
5. **Disabled:** 60% opacity and `cursor: not-allowed`. When the reason is not obvious, the tooltip or a line next to the control says why.
6. **Hover:** hover styles sit inside `@media (hover: hover)`, so a touch screen does not keep a stuck hover.

### 6.2 Fields

1. **Text fields** use `.field`: a muted label above, then the input in `--bg` with a 1px border. Focus draws a 1px accent border and outline.
2. **Dropdowns** use `Select`, built on Bits UI, with the same popup on every device. A `field` dropdown fills a form row, a `compact` one sits in a toolbar, and a `chip` is a small pill with a caption, used for filters and in the bulk bar.
3. **Tags** use `TagPicker`, a Bits UI combobox that picks existing tags or creates a new one.
4. **Dates** use `DatePicker` and `DateTimePicker`. The time drops under the date when the row is narrow.
5. **Checkboxes:** every checkbox is a ring, filled with the accent and ticked when checked. `input[type="checkbox"]` is styled globally. Never use a native or a square checkbox.
6. **Errors:** a message in `--danger`, with `role="alert"`, saying what went wrong and how to fix it. A field's error sits under that field. Only an error about the whole form sits under the form.

### 6.3 Lists and rows

1. **Task list:** rows hang off a vertical line, each with a ring that ticks the task done. Groups have a heading with a dot and a count.
2. **Transactions:** each day is a stop with a heading and the day's total, and its rows hang off the line. Amounts are right-aligned, and income is green.
3. **Board:** a column has a 2px rule on top and no card around it. Cards are surface-colored with a 1px border.
4. **Badges:** pills with a 1px border. Priority uses `--danger` for urgent and high and `--warning` for medium, and the badge says the priority. Tags use `--tag`.
5. **Avatars:** a round circle with the initials, in the accent color for you and purple for others. An unassigned task shows a dashed empty circle.
6. **Empty, loading and error:** an empty list says what to do next, such as "Add a task". Loading shows a skeleton in the shape of the content, only after 300ms, so fast loads do not flash. A failed load says what went wrong and has a "Try again" button.

### 6.4 Bulk selection

1. **Picking:** Ctrl or Cmd-click toggles a row and shift-click picks a range. On a touch screen holding a row picks it, and rows have no checkboxes. Once something is picked a plain click toggles too.
2. **Look:** a picked row has a 12% accent background, and a picked board card an accent border and outline.
3. **Bar:** a bar floats at the bottom of the content with a 1px border, a clear button first, then "N tasks selected" and the changes as chip dropdowns. Delete asks for confirmation with a red check and a cross. Escape clears the selection.
4. **State:** `src/lib/selection` holds one `Selection` for tasks and one for transactions.

### 6.5 Projects

1. **Color dot:** a project's `colorIndex` picks `--c1` to `--c6`, drawn as a round dot, so a project has the same color everywhere. It shows in the Projects list, in the badge and in the Project dropdown.
2. **Badge:** a pill with a 1px border, the color dot and the project name, in `ProjectBadge`. It appears in the task side panel and the transaction panel, and not in list rows, which stay quiet.
3. **Project dropdown:** a `Select` with "No project" first, then the active projects with their dots. An archived project appears only while a task or transaction still has it, as "Name (archived)". Filters list every project and start with "Any" or "All projects".
4. **Bulk chip:** the bulk bars have a "Project" chip that starts at "Choose". "No project" removes the project, and a project name moves the picked items into it.
5. **Projects page:** active projects first, then archived, in groups with a heading, a dot and a count. A row opens the dialog, which has the name, description, status, owner, dates and color. The footer has a trash can that asks with a red check and a cross, and a check that saves. Archiving is the Status field.

## 7. Motion

1. **Only on an action:** a dialog or panel opening or closing, a card moving, a group collapsing, a checkbox ticking, a progress bar filling, the phone pill sliding. No entrance animation on page load or on every section, and no hover effects on cards. The one exception is Today, where the line draws down once per visit.
2. **Always ease in and out:** every curve is `easeInOutExpo`, `var(--ease)` in CSS. The one exception is `var(--sheet)` (320ms, ease out) for a bottom sheet, because a full-height move on `easeInOutExpo` looks like a jump. Use `var(--motion)` (150ms) for color and border, `var(--slide)` (160ms) for movement and `var(--glide)` (260ms) for the pill that slides between tabs in CSS, and `expoInOut` in Svelte transitions. Never `linear` or the default `ease`.
3. **Helpers:** use `panel`, `arrive`, `collapse`, `period` and `leave` from `src/lib/motion.ts`, and `ms()` for any other duration, because only `ms()` returns 0 for people who ask for reduced motion.
4. **Properties:** animate only `transform` and `opacity`, never `width`, `height`, `top` or `left`. The one exception is the sliding highlight behind tabs and segments (`SlideHighlight`), whose edges move apart so it stretches without distorting its round corners.
5. **Reduced motion:** a global `prefers-reduced-motion` block in `app.css` switches off every transition and animation.
6. **Dragging:** a dragged item follows the pointer with no easing. Only what happens after the drop animates.
7. **Popups:** every popup comes from Bits UI, so focus, Escape, outside click, scroll lock and layering are not written by hand.
   - **Dialogs:** use `Modal` (a Bits `Dialog`). It grows from 97% to full size while it fades in, over `var(--slide)`, and on phones it is a bottom sheet that slides up and back down over `var(--sheet)`, nearly full height when `sheet` is set. A dialog that replaces another takes its place without sliding. The header and footer stay in view and only the fields scroll.
   - **Veil:** one veil for every popup, the page's own `--bg` at 45% (the global `.scrim` in `app.css`). A popup never sets its own veil color.
   - **Confirm:** ask with `ask()` from `src/lib/confirm`, never the native `confirm()`, except where the answer must be synchronous.
   - **Menus, tooltips, selects:** use `ContextMenu`, `IconButton`, `Select` and `CommandPalette`, not new hand-built popups.

## 8. Writing

1. **Plain verbs:** buttons and labels say what happens, in sentence case, such as "Create task", not "Submit".
2. **One name:** an action keeps the same name in every place, so a button that says "Delete task" produces a message that says "Deleted".
3. **Errors:** say what went wrong and how to fix it, in the interface's voice and without an apology.
4. **Empty states:** point to the next step.
5. **No decoration:** no emoji, no exclamation marks, no filler such as "Please" or "Oops".

## 9. Accessibility and responsive

1. **Focus:** every control shows a 2px accent outline on keyboard focus, offset by 2px.
2. **Names:** every icon-only control has an accessible name, and every dialog has a title that names it.
3. **Keyboard:** N adds an item on the task and finance pages, Escape closes or clears, Ctrl+Enter confirms a form, and rows open with Enter.
4. **Touch:** on a coarse pointer every target, buttons included, is at least 2.75rem (44px), and a shift-click or Ctrl-click feature has a hold alternative.
5. **Semantics:** use the native element for the job: `button` for actions, `a href` for navigation, a `label` for every input. Each page has one `h1` (its title, the 44px name on a phone), headings in order with none skipped, and the landmarks `header`, `nav` and `main`.
6. **Checking:** check every change from 320px wide up, at 200% zoom and with the browser font size at 20px. Nothing is cut off or overlaps, and nothing scrolls sideways except a table that says it does.

## 10. Money, dates and places

1. **Money:** an amount is written in its own currency, never converted. INR keeps lakh grouping and the rupee sign followed by a space, such as `₹ 1,85,000.00`. Every other currency groups in thousands with a dot for decimals, takes its sign and its minor-unit digits from `Intl`, and has no space after a symbol, such as `$1,234.56`, `€1,234.56` and `¥1,200` (yen has no decimals). A symbol made of letters gets a space, such as `CHF 123.45`. The minus sign is a true minus.
2. **Workspace currency:** a workspace has a default currency (Settings, Workspace). A new account or budget starts with it, and every currency dropdown defaults to it. Existing accounts and budgets keep their own. Totals, charts and summaries count the workspace currency only, because amounts of different currencies cannot be added.
3. **Typing an amount:** the field reads the digits of the currency of the account, so `1.5` is refused for yen and a third decimal is refused for dollars. Nothing is rounded.
4. **Dates:** days read like `Wed 16 Dec`, and times use 24 hours, such as `14:30`.
