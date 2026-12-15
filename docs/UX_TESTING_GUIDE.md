# UX End-to-End Testing Guide

The UX harnesses verify user-visible behaviour of the real Terminal and Web
interfaces. They differ from the agent end-to-end scenarios in
`e2e-tests/scenarios`: those test engine and tool workflows, while UX tests
test what a user can see and do in the interfaces.

Only the model endpoint is mocked. The Terminal UI, Web server, WASM client,
session handling and browser are real.

## Where Tests Live

```text
e2e-tests/
  harness/                 shared mock model, scenarios, temp roots and helpers
  ux/
    terminal/              terminal screen model used by the TTY harness
    tty/                   pseudo-terminal driver and Terminal UX tests
    cdp/                   narrow Chrome DevTools Protocol client
    web/                   Chromium driver and Web UX tests
```

The shared interaction models also have fast unit tests:

- `source/utils/chat/interaction`
- `source/utils/chat/sidebar`
- `source/utils/chat/layout`
- `source/utils/chat/commands`

Use those for exhaustive policy cases. Use the UX harnesses for complete user
journeys where input handling, rendering, layout and backend effects meet.

## Running Tests

```bash
make test-e2e-ux-tty
make test-e2e-ux-web
make test-e2e-ux
```

The underlying commands are ordinary Go tests:

```bash
go -C e2e-tests test ./ux/tty -count=1 -v
go -C e2e-tests test ./ux/web -count=1 -v
go -C e2e-tests test ./ux/web -run TestFooterAndSidebarLayout -count=1 -v
```

Requirements:

- Go and a pseudo-terminal implementation supported by `creack/pty` for the
  Terminal harness;
- Chromium or Chrome for the Web harness;
- the local `../gooey` checkout because the Web test setup invokes the
  repository Web build.

The Web harness searches `EXOCOMP_CHROMIUM`, `CHROMIUM`, then common Chromium
and Chrome executable names. Set one explicitly when several browsers are
installed.

Both test mains build their binaries once. The Web main also rebuilds the WASM
application and embedded Web assets, so generated files under
`source/ui/web/public` are refreshed during the run.

## Terminal Harness

`e2e-tests/ux/tty` starts the real `source/cmds/exocomp` binary in a
pseudo-terminal. It sends actual terminal input and interprets output with the
screen model in `e2e-tests/ux/terminal`.

The driver provides:

```go
driver, err := ttyux.Start(binary, arguments, environment, width, height)
driver.Type("/files.")
driver.Press("tab")
driver.Press("ctrl+s")
driver.Press("down")
driver.Resize(110, 40)
driver.WaitText("files.Read", 5*time.Second)
driver.WaitNoText("No changelog or open bugs yet.", 5*time.Second)
driver.Screen.Text()
driver.Close()
```

Supported named keys currently include `tab`, `escape`, `enter`, `up`, `down`,
`ctrl+s` and `ctrl+q`.

The screen model handles cursor positioning, clearing, erasing, carriage
returns, backspace, scrolling, OSC sequences and incomplete UTF-8 or escape
sequences split across PTY reads. It is intentionally a small terminal
emulator, not a renderer that shares code with the application. Do not import
Terminal UI buffers to make assertions; tests must inspect what the terminal
would display.

Failures include the final screen when a wait times out or the process exits.

Typical Terminal UX checks:

- completion rows appear and selection follows arrow keys;
- accepting completion changes the prompt and opens parameter completion;
- sidebar content and footer hints appear at the right layout class;
- resizing collapses sidebars while retaining the footer;
- `/agents` and `/sidebar` toggle sidebars;
- Ctrl+S sends one model request and displays the scripted reply;
- role profiles show the correct Activity sidebar empty state.

## Web Harness

`e2e-tests/ux/web` builds the WASM application, starts the real
`exocomp-web` server on a free port and launches headless Chromium. Tests talk
to Chromium through `e2e-tests/ux/cdp`.

Every browser gets a newly created profile from `os.MkdirTemp`. The profile is
removed when the driver closes. Chromium is launched with:

- `--headless=new`;
- `--remote-debugging-port=0`;
- `--remote-allow-origins=*`;
- `--user-data-dir=<temporary profile>`;
- `--password-store=basic` and `--use-mock-keychain`.

The password-store and mock-keychain flags keep credentials inside the
temporary profile and avoid desktop keyring or password prompts. Do not launch
tests with a shared profile or the user's normal browser profile.

The same rule applies to manual Chromium launches while debugging or taking
comparison screenshots. Always pass a fresh profile directory below `/tmp`
(for example `--user-data-dir=/tmp/exocomp-chromium-profile-manual`) together
with `--no-first-run --no-default-browser-check --password-store=basic
--use-mock-keychain`. Without the temporary profile and password-store flags,
Chromium can block on a desktop password dialog and appear stuck.

Web UX tests can optionally save screenshots for visual comparison by setting
`EXOCOMP_UX_SCREENSHOT_DIR`:

```bash
EXOCOMP_UX_SCREENSHOT_DIR=/tmp/test make test-e2e-ux-web;
```

The PNG files are development artifacts under `/tmp/test` and are not
committed.

The harness reads the selected debugging port from `DevToolsActivePort`, opens
a page target and uses the flattened protocol session. The page driver
supports navigation, evaluation, trusted key events, text insertion and
viewport changes.

Interaction rules:

- focus and click the real controls;
- use `Input.insertText` for ordinary typed text;
- use `Page.Press` for keys whose defaults matter, such as Tab, Enter, arrows,
  Escape and Ctrl+S;
- inspect state with `Runtime.evaluate` after the action;
- never set `textarea.value` to simulate typing;
- never dispatch synthetic JavaScript keyboard events;
- add protocol input helpers when testing IME composition or other browser
  input modes that cannot be represented by ordinary typing.

The protocol client lives in `e2e-tests/ux/cdp`. It is deliberately separate
from the product browser tool, which has sandbox and capability rules that do
not belong in a test harness.

Typical Web UX checks:

- completion popover contents, selected row and accepted text;
- footer status and hints during and after a response;
- composer, completion and footer geometry relative to sidebars;
- sidebar visibility and widths across wide, standard and compact classes;
- sidebar toggling by real keyboard submission;
- Activity sidebar updates after a real tool execution;
- role-specific Activity sections.

Prefer boolean DOM expressions in `WaitEval`, for example:

```go
err := driver.WaitEval(`(() => {
    const footer = document.querySelector('chat-footer').getBoundingClientRect();
    const messages = document.querySelector('message-list').getBoundingClientRect();
    return messages.bottom <= footer.top + 1;
})()`, 5*time.Second)
```

The expression should describe a user-visible relationship. Do not reach into
controller objects or test-only state.

## Mock Model Synchronisation

`harness.NewMockLLM` records requests and serves scripted turns. Each UX test
creates a fresh mock and isolated workspace and home directory.

When a test causes a model request, synchronise with the mock rather than
sleeping:

```go
if err := mock.WaitForRequests(1, 10*time.Second); err != nil {
    t.Fatal(err)
}
```

Then wait for the visible consequence of the response. A request count proves
the backend was called; it does not prove the UI displayed the result.

Use different roles and real tool calls when testing role-specific behaviour.
For example, the Activity refresh scenario starts the server with the `coder`
role so `changelog.Add` is permitted, executes it through the composer and waits
for the changelog entry to appear in the sidebar.

## Waiting and Failure Handling

Do not use fixed sleeps to synchronise UI state.

- Terminal tests wait for visible text or for text to disappear.
- Web tests wait for a DOM predicate or computed relationship.
- Backend effects wait through mock request signals.
- Viewport tests wait until the shared layout class has changed and then assert
  the resulting geometry.

All waits are bounded and report useful context. `WaitEval` includes the last
expression value and a body excerpt. Terminal waits include the final screen.
Use `-v` and a narrow `-run` pattern while investigating a failure.

When adding a new wait condition, describe the smallest observable readiness
condition. Waiting for an implementation detail such as a timer or animation
frame usually makes the test less reliable.

## Style Assertions

Behaviour assertions and style assertions have separate purposes.

For Web styles, read `getComputedStyle` and compare resolved values with the
semantic role in `app/public/app/theme.css`. Existing tests check:

- unified monospace typography and `16px / 20px` cell metrics across transcript,
  sidebars, composer and footer;
- transcript and composer cell offsets (`2ch`/`3ch`), flat message rails and
  message spacing;
- composer surface and text roles;
- focused composer rail colour and main-coloured input text;
- sidebar panel background, title spacing, selected agent accent, bold emphasis
  and the `▸` selection marker;
- completion palette placement below the prompt, raised-high panel background
  and accent-on-accent-text selection;
- semantic markdown and table elements keeping alignment classes while using
  terminal-like flat styling.

For Terminal styles, component tests inspect rendered cells and style
attributes directly. The PTY screen model currently preserves text and cursor
layout but not full SGR attributes, so Terminal colour assertions belong in
component tests unless the screen model is extended.

Do not compare a Web screenshot with a Terminal screen. Fonts, glyph shapes
and pixel density differ. Check semantic roles and layout relationships across
platforms, and use platform-specific rendering checks for appearance.

## Writing a New UX Test

1. Decide whether the behaviour belongs in a shared unit test, a UX test or
   both. Policy belongs in shared tests; wiring and rendering belong in UX
   tests.
2. Add a handler state to the Terminal and Web implementations in the same
   change.
3. Write a Terminal scenario using real PTY input when the Terminal is the
   reference.
4. Write the matching Web scenario using trusted keyboard input and DOM
   observations.
5. Assert the backend effect when the action has one. Check that a tool ran
   once or that a workspace value changed, not only that a label appeared.
6. Cover both layout classes affected by the change and include an empty state
   or error state where relevant.
7. Run the focused tests, the full UX suites and the linters.

```bash
make lint-source
make lint-app
make lint-e2e
make test-e2e-ux
```

The repository linter is strict about file and function layout, blank lines,
guard clauses and error prefixes. New harness helpers and test files must pass
`make lint-e2e`; test files are named after their matching source file where
the linter requires it.

## What Belongs at This Layer

Good UX scenarios:

- complete a tool name, accept it, enter a parameter and execute it once;
- resize across responsive classes while a completion is open;
- submit a message and observe busy footer state, reply and restored hints;
- toggle a sidebar through the same command a user types;
- show role-specific Activity content and refresh it after a real tool call.

Poor UX scenarios:

- every permutation of case-insensitive completion matching;
- testing a pure projection function through a browser;
- setting internal controller state directly;
- waiting for a specific spinner animation frame;
- asserting exact pixel coordinates across unrelated layouts.

Keep the harness small enough that every failure names a user-visible contract.
