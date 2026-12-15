# UI Components and Interaction Decisions

This document records the architectural decisions shared by the Terminal UI
and the Web UI. The Terminal UI is the behavioural and visual reference. The
Web UI adapts the same concepts to browser input and rendering.

The goal is not one renderer. The goal is one vocabulary, one set of
behavioural decisions and one set of visual roles, with thin platform
adapters around them.

## Shared Vocabulary

The same concepts are used in both interfaces, even when a legacy type or
element name has not yet been renamed.

| Concept | Responsibility |
|:--------|:---------------|
| Conversation | Transcript messages and their presentation state |
| Composer | Native editor and its current text and selection |
| Completion | Candidate rows, selection and dismissal |
| Footer bar | Status, activity and keyboard hints below the composer |
| Agents sidebar | Active and available agents with role and status |
| Activity sidebar | Role-specific changelog, bugs, assets and findings |
| Dialog | Questions, permissions and other modal workflows |

The Terminal `Footer` and the Web `chat-footer` contain more than the footer
bar: they are the composer pane. The footer bar itself is only the status and
hint row.

Shared concepts live under `source/utils/chat/` and are imported by both the
normal binary and the WASM application:

- `interaction` owns completion, selection, accepted edits and the footer hint
  model;
- `sidebar` owns sidebar sections, entries and role profiles;
- `layout` owns responsive layout classes and sidebar visibility;
- `commands` owns slash-command parsing and tool resolution.

Shared packages must not import Terminal components, Gooey bindings,
`syscall/js`, or application-only schemas. The interaction package has an
architecture test that enforces this boundary.

## State Ownership

A UI component does not own chat policy and does not call a sibling component
to change its state.

The controller owns the shared state model. Components translate platform
input into semantic intents and render view models supplied by the
controller. Native editors own the actual text and caret because browser
editing, selection, undo and input methods must remain native.

A typical flow is:

1. The editor supplies a text and caret snapshot.
2. The shared interaction session updates completion rows.
3. The controller renders the completion model.
4. On acceptance, the shared session returns an edit range and replacement
   text.
5. The adapter applies that edit to its native editor.

The controller, not the widget, keeps completion and footer state across
re-renders.

## Completion and Submission

Completion policy is shared. Given tool descriptors and input text, the
shared session decides candidate matching, ordering, limits, labels, selected
row and acceptance text.

Decisions:

- Tool and command names complete before whitespace.
- Built-in commands are appended to matching tool completions.
- Parameters of a known tool complete after whitespace. Assigned parameters
  are omitted and remaining parameters are sorted by name.
- Required parameters display `name=*`; optional parameters display `name=`.
- Parameter rows display `[type] description` when a type is known.
- Accepting a tool or command replaces the whole input with a trailing space.
- Accepting a parameter inserts `name=` at the caret, adding a separating
  space when the preceding text is not whitespace.
- Completion is dismissed until the text or caret changes.
- The Web UI does not auto-insert the next required parameter while typing.
  Insertion happens only on acceptance.

The Web editor keeps native printable input, deletion, paste and undo. Only
keys that need shared policy are intercepted:

| Input | Behaviour |
|:------|:----------|
| `Tab`, `Enter` with completion open | Accept completion |
| `ArrowUp`, `ArrowDown` with completion open | Move completion selection |
| `Escape` with completion open | Dismiss completion |
| `Tab` with completion closed | Insert four spaces |
| `Ctrl+S` | Submit the composer |
| `Ctrl+ArrowUp/Down` | Select previous or next agent |
| `Alt+ArrowUp/Down` | Scroll the transcript |

Text snapshots use rune offsets in shared code. The Web adapter converts
between rune offsets and UTF-16 selection offsets. Terminal text already uses
rune offsets.

The Web adapter applies accepted edits through a native browser editing
command so undo remains available. It falls back to range replacement only
when the native command is unavailable.

Input method composition is explicit: no completion action is processed while
composition is active, and the snapshot is refreshed when composition ends.

Submission is classified once: input beginning with `/` is a command or tool
call; other input is a message. Built-ins are handled by the client. Commands
that have no meaningful browser equivalent, such as quitting the application
or OSC52 copy, report that they are unavailable instead of pretending to
succeed.

## Footer Model

The shared footer model selects status, activity state and ordered hint
actions. Idle status is `Waiting for your instructions`; LLM activity displays
`Agent is working…`; errors use the same status position. The Terminal and Web adapters supply physical keys only for actions
they support. An unsupported action is omitted rather than advertised.

When status indicates activity:

- the send and tools hints are hidden;
- the agents, scroll and quit actions remain when supported;
- the Web footer displays a waiting status while a request is in flight.

Each adapter renders the status on the left and bindings on the right. The
Terminal uses terminal cells and the Web uses CSS flex layout, but both derive
the content from the same model.

## Sidebars

Both sidebars are projections of the shared sidebar model. The model contains
a title, optional empty message and sections of entries. An entry has a title,
detail, status, selected state and tone.

The Agents sidebar is built from an ordered agent list. Its panel title is the
only collection label; unlike Activity it has no redundant section heading. The active agent is
listed first, with remaining agents sorted by name. Active agents report
`idle` or `thinking`; other agents use their reported status or `unknown`.
Selection is explicit model state, not inferred by the renderer.

The Activity sidebar has the fixed title `Activity` in every session. Its sections are selected by the active agent's role:

| Role profile | Sections |
|:-------------|:---------|
| `software-lead` and default roles | `CHANGELOG`, `OPEN BUGS` |
| `pentest-lead` | `ASSETS`, `FINDINGS` |

Changelog entries are ordered newest first. Open bugs and assets are ordered
by file/symbol or asset type/value. Fixed bugs are omitted. Findings include
severity in the title, endpoint and parameter in the detail, and use the error
tone. Empty messages describe the current profile.

The Terminal obtains records from its in-process tools. The Web obtains the
same records through session endpoints, including `/api/session/assets` and
`/api/session/findings`. Projection, filtering and formatting happen in the
shared sidebar package.

Sidebar selection is a navigation request. A sidebar displays the selected
agent and emits a selection intent; it does not change the active agent itself.
`/agents` and `/sidebar` toggle sidebar visibility in both interfaces.

## Responsive Layout

Visibility uses three shared layout classes rather than ad-hoc per-component
media queries.

- **compact:** neither sidebar is visible;
- **standard:** Agents is visible;
- **wide:** both sidebars are visible.

The shared layout package also owns sidebar width shares and minimum and
maximum sizes. Adapters provide thresholds and units suitable for their
platform.

| Policy | Terminal | Web |
|:-------|:---------|:----|
| Layout input | Terminal columns | Browser viewport pixels |
| Agents threshold | above 100 columns | above 760 pixels |
| Activity threshold | above 124 columns | above 1000 pixels |
| Agents size | one fifth, 20 to 32 columns | one fifth, 180 to 280 pixels |
| Activity size | one quarter, 28 to 40 columns | one quarter, 220 to 340 pixels |

Toggling a sidebar changes its enabled state, but the layout class can still
hide it on a narrower viewport.

The Chat view uses a viewport grid: sidebars span the full content height
alongside the transcript and composer, while the composer occupies only the
middle column. The transcript and sidebars shrink and scroll internally.
Completion rows live in the composer pane flow, so opening completion grows
the footer upward without covering other panes. No measured footer height or
fixed offsets are used.

## Visual Roles

The Terminal `styles` package and the Web theme use the same semantic palette
names. Scoped component CSS consumes those variables instead of introducing
local colours.

- Page and sidebar surfaces use the main, aside and raised backgrounds.
- Muted details use the muted text role.
- Selected Agents sidebar entries use accent text with bold emphasis and the
  `▸` marker; selected completion rows use accent text on the accent
  background.
- Focused composer rails use the success feedback role.
- Command-mode composer rails use the accent role.
- Bugs, findings and errors use the error feedback role.
- Sidebars are flat panels. Card borders, rounded corners and shadows are not
  added to match Terminal appearance.
- Web sidebar entries have no permanent background. Hover is a Web-only
  affordance and uses the raised background; focus uses an accent outline.
- The composer status row uses the main background; the prompt and completion
  panels use the composer and raised-high backgrounds.
- Collapsed system, reasoning and tool entries use the `▸`/`▾` disclosure
  markers and role-coloured rails.

Terminal-specific glyphs such as the prompt rail and bottom cap are rendering
details. The Web expresses the same roles with borders and backgrounds rather
than printing terminal glyph characters.

Typography is shared through semantic tokens: both UIs use a single monospace
family for transcript, sidebars, composer, footer and completion rows, with
Web cell metrics matching the terminal grid (`16px` font size, `20px` line
height, `2ch` content offsets and `3ch` composer offsets). The Web header keeps
its own presentation. Glyph rasterization remains platform-specific.

Markdown markup stays semantic (`table`, `thead`, `tbody`, `th`, `td`, lists,
blockquotes, `pre` and `details`); the Web styles those elements to match the
terminal roles, compact spacing and left/center/right alignment behavior
instead of replacing them with terminal glyph layouts.

## Platform Exceptions

These differences are intentional:

- Browser text editing, undo, selection and IME are native.
- Hover and browser focus outlines have no Terminal equivalent.
- Quitting the application cannot be provided reliably by a Web page.
- OSC52 clipboard copy is specific to the Terminal.
- Terminal cursor position is rendered by the host terminal.
- Terminal colours and Web computed colours must express the same semantic
  role, not necessarily identical glyph layout.

Additional exceptions should be documented here and covered by a UX test that
demonstrates the intended difference.

## Change Rules

When changing shared UI behaviour:

1. Update the shared model or policy, not one renderer.
2. Add or update shared unit tests for policy decisions.
3. Add or update Terminal and Web UX scenarios for visible behaviour.
4. Remove the old path instead of keeping two implementations.
5. Update this document if a vocabulary, layout, role profile or platform
   exception changes.

If an adapter needs information not present in the shared model, extend the
model deliberately. Do not reach into another component or application
engine from a renderer.
