# End-to-end scenarios

These tests run the real Exocomp engine and the real `source/cmds/exocomp-agent`
binary. Only the OpenAI-compatible model endpoint is mocked.

Each scenario lives in `scenarios/<name>/`:

- `scenario.json` — the Lead user prompt, scripted model turns per role, human
  answers, and assertions.
- `session.json` — a serialized `engine.Session` fixture. `{{WORKSPACE}}` and
  `{{MOCK_URL}}` are rewritten by the harness before restore.
- `workspace/` — optional files copied into the isolated temp playground.

## Running

```bash
make test-e2e
```

`TestMain` builds `exocomp-agent` once, isolates `HOME` from the developer's
global config, and every scenario gets a fresh temp workspace and a local mock
HTTP server.

All temporary state (isolated `HOME`, the built agent binary and the scenario
workspaces) lives in one `exocomp-e2e-*` folder under the system temp directory.
The folder is removed when the whole run succeeds. If any scenario fails, the
folder is preserved for investigation and its path is printed.

## Adding a scenario

1. Create `scenarios/<name>/scenario.json` and `session.json`.
2. Put any initial sandbox files in `scenarios/<name>/workspace/`.
3. Use `{{hired[0]}}`/`{{last_hired}}`, `{{last_question_id}}`,
   `{{last_question}}`, `{{last_question_capabilities}}`,
   `{{last_tool_result}}`, `{{last_finding_id}}`, `{{workspace}}` and
   `{{scenario_dir}}` inside scripted arguments and content. The mock resolves
   them from the request history.
4. Assertions support requirements, findings, agent status, traces, files,
   lead transcript fragments, mock tool schemas and mock user messages.

The mock identifies agents by the `Your name is "..."` and
`Your own agent role is "..."` lines in their system prompt. If a role changes
through `agents.Switch`, the next request is assigned the new role's script.


## UI UX scenarios

The UX harnesses drive the real interfaces and use the same mock model as the
agent scenarios:

```bash
make test-e2e-ux-tty
make test-e2e-ux-web
```

The TTY harness starts the real `exocomp terminal` binary in a pseudo-terminal
and interprets terminal output into a screen. It sends actual key sequences and
checks visible completion rows, footer hints and scripted model replies.

The Web harness builds the WASM app, starts the real `exocomp-web` server and
launches Chromium with a fresh profile in a temporary directory owned by the
harness and removes that profile when the browser exits.
It talks to the browser through the Chrome DevTools Protocol and sends trusted
keyboard input. The profile uses the basic password store so tests do not touch
or unlock the desktop keyring. Set `EXOCOMP_CHROMIUM` or `CHROMIUM` to choose a
specific browser binary. Browser completion tests require Chromium to be
installed.

The reusable Web UI session fixtures live in
[`sessions/`](sessions/README.md). They contain restored coordinator sessions,
hired agents and pre-populated tool state for the development and pentest
views. The Web UX tests copy them into temporary workspaces so the checked-in
fixtures stay immutable; see `ux/web/Driver_views_test.go`.
