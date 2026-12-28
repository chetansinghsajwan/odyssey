# Design

Only what you have said. Everything else is undecided and is listed as a question in `open-questions.md`.

## 1. Goals

1. **Theme:** be organized and track everything. One stop to manage your life and work.
2. a full-stack app with a proper server, deployed. It connects to platforms like Azure DevOps and GitHub Actions and syncs status, comments, descriptions and more.
3. **Another goal (not the end goal):** integrate into an environment full of similar apps, so they work together smoothly.
4. **Name:** Odyssey.

## 2. Scope

1. **Domains:** tasks, time tracking, finance tracking, health, habits and mood, and notes.
2. **Users:** individuals is priority, teams is second, companies if possible.
3. **Platforms:** web apps and platform apps. Prefer solutions that reuse the web app's frontend design for the platform apps.
4. **Platform app tech:** Tauri.
5. **Supported platforms:** Windows, macOS, Linux, Android, iOS.
6. **Performance:** important.
7. **Tauri fallback:** if Tauri fails, fall back to web only while exploring other solutions. The goal is to reuse the logic.
8. **Offline:** read-only offline for now (cached data can be viewed but not changed). Full offline with sync later.

## 3. Frontend

1. **Framework:** Svelte, with SvelteKit as an SPA.
2. **Language:** TypeScript.

## 4. Planning features

2. **Kanban board.**
3. **Sprints.**
4. **Working days:** choose which days are working days, with templates for popular choices (for example the weekend).
5. **Leaves and holidays:** add them.
6. **Task status.**
7. **Timeline granularity:** 1 cell is 1 day by default, and the timeline can expand to 2 cells or 4 cells per day.
8. **Sync:** status, comments, descriptions and more, with Azure DevOps and GitHub Actions.

## 5. Backend and database

1. **Database:** Postgres.
2. **Backend:** Go.
3. **API:** HTTP server, REST with JSON, described by an OpenAPI spec.
4. **Hosting:** free tiers. Postgres on Neon. Backend on Google Cloud Run.
5. **Sign-in:** email and password, Google, Apple, Microsoft, GitHub.
6. **Dev database:** local hosted for now.
7. **Sessions:** opaque session tokens, stored hashed in a sessions table. A client sends one as a bearer header (the apps) or a cookie (web), and it can be revoked per device.
8. **Password hashing:** argon2id.
9. **Email verification and password reset:** later, not in the first sign-in step. They need an email provider.
10. **Account linking:** a user can have several sign-in methods. A Google, Apple, Microsoft or GitHub sign-in links to an existing account with the same email only when the provider verified that email.

## 6. Task structure

1. **Hierarchy:** a task can have subtasks.
2. **Dependencies:** a task can depend on another task.
3. **Scheduling:** a task has a start, an end and a duration. Duration is the default way to schedule: the end is computed from start and duration, unless the user pins the end, in which case the duration changes. Duration counts working days only, so the end skips non-working days, leaves and holidays.
4. **Status:** the app provides preset statuses, and the user can customize them (add, remove).
5. **Fields:** title, description, assignee, tags, priority, external links (the linked Azure DevOps work item or GitHub issue), plus start, end, duration and status.
6. **Calendar period:** the time period set in the calendar to work on a task is its start and end.
7. **Comments:** tasks can have comments.

## 7. Time tracking features

1. **Timer.**
2. **Manual entries.**
3. **Link to tasks:** a time entry is attached to a task.
4. **Duration vs actual:** compare a task's duration with the time spent.
5. **Timesheet:** daily and weekly.
6. **Reports.**
7. **Sync:** time to Azure DevOps.

## 8. Finance tracking features

1. **Income and expenses.**
2. **Accounts.**
3. **Categories and tags.**
4. **Budgets.**
5. **Recurring transactions.**
6. **Reports.**
7. **Link to tasks:** a transaction can be tied to a task.
8. **Transaction fields:** amount, credit or debit, location of the transaction, tags.
9. **Receipt parsing:** for the future. Transactions auto-parsed from items like a shopping receipt. Free options only, run on our own server. The tool is not chosen.
10. **Splitting:** split a transaction with friends. Friends do not need accounts, but it is better if they can have one. The design is not final: there will be contacts, and splits can be linked to contacts.

## 9. Repo structure

1. **Repo:** one repo, with `frontend/` and `backend/` directories.
2. **Database:** no separate repo. Migrations live in the backend.
3. **Apps:** one app for all three domains (tasks, time tracking, finance tracking).
4. **Tauri shell:** lives in `frontend/src-tauri/`.
5. **Platform builds:** Windows, macOS, iOS and Android builds are done in CI/CD, not locally.

## 10. Tooling

1. **Defaults:** the tool choices in your global agent instructions apply (dev env, task runner, formatters, linters, scanners), except where listed here.
2. **Hooks, formatting and linting runner:** hk, instead of treefmt and lefthook. One global include and exclude config.
3. **Go:** gofumpt to format, golangci-lint to lint.
4. **SQL:** sqruff to format and lint.
5. **Frontend tests:** Vitest.
6. **Migration tool:** goose.
7. **Hooks:** pre-commit runs fmt and check (quick checks only). Pre-push runs test and scan, only for the main branch. The `pkl` CLI is not used (hk's built-in evaluator is enough).
8. **hk custom steps:** for tools hk has no built-in for (sqruff, statix, semgrep, trivy, svelte-check, Vitest), write them in `.config/hk.pkl` at setup, once the repo has code.
9. **hk and Taskfile:** hk runs the tools. The Taskfile tasks (`fmt`, `check`) call hk.
10. **Rust (Tauri shell):** the global Rust defaults apply to `frontend/src-tauri/` (rustfmt, clippy, cargo-nextest, cargo-deny).

## 11. Integrations

Sync features, not a priority.

1. **Tasks:** the app's task functionality should work with similar apps: Azure DevOps, GitHub Projects, Google Tasks, Microsoft To Do, Apple Reminders, Todoist.
2. **Calendar:** the app's calendar functionality should work with similar apps: Google Calendar, Apple Calendar, Outlook Calendar.

## 12. Data model

The tables and their columns are not decided yet. These rules are.

1. **Ownership:** every record belongs to a workspace. A user gets a personal workspace, and a team is a shared workspace with members.
2. **IDs:** UUIDv7 primary keys.
3. **Money:** stored as integer minor units plus a currency code.
4. **Sync fields:** every table has `created_at`, `updated_at` and `deleted_at` (rows are soft-deleted).
5. **Subtasks:** unlimited nesting.
6. **Dependencies:** all four types (finish-to-start, start-to-start, finish-to-finish, start-to-finish), with an optional lag.
7. **Statuses:** stored per workspace, and each status has a category (to do, in progress or done).
8. **Task start and end:** stored as timestamps.
9. **Assignee:** a task has one assignee.
10. **Working week:** the workspace sets a default template, and a member can override it. Holidays belong to the workspace and leaves to the user.
11. **Priority:** none, low, medium, high, urgent.
12. **Tags:** one tag table per workspace, shared by tasks and transactions.
13. **External links:** a generic links table (task, provider, external ID, URL, last synced time), so a task can link to several systems.
14. **Time entry:** stored as a start and a duration. It may belong to no task.
15. **Running timer:** a flag on the time entry. A running entry has no duration yet, and the duration is filled when it stops.
16. **Task duration unit:** stored in hours of working time. The working-week template says how many working hours a day has, so 16 hours is 2 working days. The end skips non-working days, leaves and holidays.
17. **Preset statuses:** a new workspace starts with Backlog, To do, In progress, In review and Done. Backlog and To do are in the to do category, In progress and In review are in the in progress category, and Done is in the done category.
18. **Working clock:** the workspace has a time zone, and each working weekday has a start time and a number of hours. The clock runs only inside those hours, skipping non-working days, holidays and leaves. For example, 16 hours from Monday 09:00 on 8-hour days ends Tuesday 17:00.
19. **First task slice:** tasks, statuses and a kanban board, with subtasks, dependencies and the working-day scheduling logic.
20. **Receipt files:** stored on local disk behind a small storage interface, so object storage can replace the disk later.
21. **Recurring transactions:** the rule is stored and the upcoming ones are listed. The user confirms each one to turn it into a transaction. There is no background job.
22. **Transfers:** one row with a from account and a to account. A transfer never counts as income or expense in charts.
23. **Finance presets:** a new workspace starts with the categories Housing, Groceries, Food and drink, Bills, Entertainment, Transport and Income, and one account named Cash. All are editable.
24. **Workspace currency:** a workspace has a default currency, set in the workspace settings. It is USD for a new workspace, and the workspaces that existed before it stay in INR. Wherever a currency can be specified, such as on an account or a budget, it defaults to the workspace's currency.
25. **Projects:** a project has a name, a description, a status (active or archived), a start and an end date, an owner and a color. A task, a transaction and a time entry can each be linked to one project. Deleting a project keeps what was linked to it.

## 13. UI design

Colors are decided separately from the rest of the design: they are theme palettes. Tide is the default palette. Ink and amber, the original palette, is still built in. It is better than the editor palettes tried, and palettes designed for coding, such as Ayu Dark, are not used.

1. **Navigation:** a left sidebar for the domains (today, tasks, calendar, finance, projects and settings), with the content to its right. The sidebar is a route: each domain is a stop, a ring on a vertical line, and the current stop is filled. On a wide screen it can be hidden with a button in its header and shown again with a button at the top left of the page, and the choice is kept on the device. On phones the bottom bar has at most four tabs (Today, Tasks, Time and Money), as icons in the style of the Claude app: no labels, no border above it, muted icons, and a soft rounded pill behind the current one that slides between tabs. Every other page is in the sidebar, which opens as a drawer from a menu button in a top bar.
2. **Density:** comfortable.
3. **Shape:** soft corners (6px radius for controls, 10px for panels) and thin 1px borders, with no shadows.
4. **Typography:** two fonts bundled with the app, so every platform shows the same type. Literata, a serif, is for page titles, dates and group headings. Source Sans 3 is for the interface and the data, and has a plain zero, so amounts stay clean. It is not the system font stack.
5. **Task detail:** a side panel beside the board on wide screens, and a full-screen sheet on phones.
6. **Themes:** built-in palettes, picked in settings. The app follows the device's light or dark setting by default. Every color in the app comes from the theme's tokens. The built-in themes are Tide (the default) in light and in dark (deep water), Ink and amber in light and in four dark variations (deep navy, soft navy, charcoal and ink black), Forest in light and dark, and Warm paper in light and dark. Tide's accent is teal, and its orange "now" color marks the present: the current stop, today in the calendar and the gantt chart, and the now marker on Today.
7. **Motion:** subtle and fast, with none for users who ask for reduced motion.
8. **Icons:** Lucide line icons.
9. **Transaction list:** grouped by day, with a daily total on each day and two-line rows. A column beside it shows the month's income, expenses and net, the budgets as progress bars, and the upcoming recurring transactions. Amounts are shown in INR.
10. **Task pages:** the task list, task view, task edit, task create and gantt chart designs are agreed. The task list groups by status, the view and edit are a side panel, create is a dialog, and the gantt chart shows a task tree, day columns, dependency arrows and zoom by day, week or month.
11. **Finance pages:** the transaction create and edit dialog, the transaction view panel and two chart views (overview and trends) are agreed. Each chart has a table view, and each category keeps its own color in every chart.
12. **Calendar and timeline:** one Calendar page in the sidebar shows tasks and transactions together, with a toggle for each. The next due recurring transactions are shown too. The calendar has month, week and day views, and dragging a task to another day reschedules it. The timeline is a day-by-day agenda, a vertical list grouped by day.
13. **Sign-up and sign-in:** a sidebar beside the form, as in the Untitled UI multi-step form and fintech onboarding references. The sidebar shows the brand, the tagline and the sign-up steps. The form is on the right. Sign-up has two steps: name and email, then password. Sign-in uses the same layout without steps. Both offer continue with Google, Apple, Microsoft and GitHub. These are placeholders for now and are not connected to a backend.
14. **Logo:** a ring cut by a diagonal path, like a black hole or a planet with a ring, drawn as a thick O with a thin line through the gap. It shows beside the name in the sidebar and on the sign-in pages, is the favicon, and is the app icon on every platform, white on the navy accent.
15. **Today:** the first page after signing in. It shows the date and one vertical line with the day's tasks on the left and the day's money on the right: overdue and planned tasks around a now marker, and the transactions of the day. Below it a line says how many tasks start tomorrow. Open tasks are open rings, done tasks are filled, and transactions are diamonds.
16. **Bulk editing:** the task list, the task board and the transaction list can edit or delete many items at once. On a computer, Ctrl or Cmd-click picks an item and shift-click picks a range. On a touch screen, holding an item picks it, and there are no checkboxes. A bar shows how many are picked and the changes: for tasks the status, priority, assignee, start date and tags, for transactions the category, account and tags, and Delete for both. A change applies to all picked items or to none, because the server has batch endpoints that run in one database transaction. Dropping a picked card on another board column moves every picked card.
17. **Context menu:** a right-click on an item shows the options for that item. For a task they include tags, delete and copy.
18. **Popups:** when a popup opens, the page behind it steps back as if zooming away, and gets a frost effect. Every popup fades the page the same way.
19. **Tasks on phones:** the switch between board, list and Gantt is a dropdown that defaults to list, and it shares one row with the filters. The filters, and on the list the group by and sort by, fold into one dropdown to save space. Add task is a round icon-only button floating at the bottom right. List rows follow Google Tasks: a circle, the title, a small due date under it, and a priority marker at the end.

## 14. Health, habits, mood and notes

1. **Health:** one domain with two separate logs, a food log (calories) and a workout log (gym), sharing one daily view.
2. **Calories:** food entries get their calories from a food database, not only typed in. The database is not chosen.
3. **Habits and mood:** a habit tracker and a mood tracker.
4. **Notes:** a journal of standalone notes, each at its own date and time. A note is not attached to other records.
5. **Build order:** notes, then habits and mood, then health.
