# Harnesses

A harness is the tool and capability envelope an agent runs inside. It is
separate from the sandbox:

- The **sandbox** answers *where* an agent may act.
- The **harness** answers *what the agent is wired to*: tools, programs,
  images, required capabilities, default sandbox and loop limits.
- The **agent profile** answers *how the agent behaves*: name, description,
  role, model, system prompt and temperature.

Several agents can share one harness while using different models, prompts and
temperatures.

## Blueprints

`source/blueprints` is the runtime definition store. It combines the embedded
agent and harness catalogs with project definitions and `.exocomp` runtime
definitions. The store tracks each entry's source (`builtin`, `project` or
`runtime`) and whether the name is built-in. Each `engine.Session` owns one
store, so tool and agent lookups use the same active catalog.

- **Blueprint**: one stored agent profile or harness definition.
- **Harness**: the tool, program, image and capability surface.
- **Agent profile**: the model, prompt, temperature and harness reference.

`c2-operator` is a worker harness for authorized C2 operations and routing. See [C2.md](./C2.md).

Built-in harness names are immutable. Project agent profiles may override a
built-in profile while keeping its built-in identity.

## Built-In Harnesses

Built-in harnesses live in [`source/harnesses/`](../source/harnesses). Each file
is a harness manifest:

```yaml
name: coder
description: Go implementation tool surface
allowed-images:
allowed-programs:
  - gitleaks
  - go
  - gofmt
  - gopls
  - gosec
allowed-tools:
  - agents.Quit
  - files.Read
  - files.Write
  - programs.Execute
```

The matching agent profile lives in [`source/agents/`](../source/agents):

```yaml
name: Peanut Coder
description: implements specifications into Go code
role: coder
harness: coder
model: huihui_ai/Qwen3.8-abliterated:27b
temperature: 0.5
prompt: |
  Your name is "{{name}}", you are an Exocomp robot. ...
```

Model, prompt and temperature deliberately stay on the agent profile. They are
agent characteristics, not part of the tool surface.

## Manifest Fields

| Field | Meaning |
|:--|:--|
| `name` | Harness name. Lowercase letters and hyphens only. |
| `description` | Short description shown by `harnesses.List`. |
| `allowed-tools` | Tool methods the harness may use, such as `files.Read`. |
| `allowed-programs` | Program names the harness may execute. |
| `allowed-images` | Container images the harness may use. |
| `required-capabilities` | Capabilities the Lead must already hold when defining the harness and pass to `agents.Hire`. These are declarations, not grants. |
| `default-sandbox` | Optional sandbox-relative default folder for `agents.Hire`. |
| `timeout-seconds` | Optional hard lifetime limit. |
| `idle-timeout-seconds` | Optional idle limit. |

`c2-operator` is a worker harness for authorized C2 operations and routing. See [C2.md](./C2.md).

Built-in harness names are immutable. Project and runtime harnesses cannot
override them.

## Runtime Harnesses

The Lead can define a new harness at runtime:

1. Ask the human for a `harnesses.Define` capability scoped to the harness name.
2. Call `harnesses.Define` with the tool surface.
3. Call `agents.Define` to attach a model, system prompt and temperature.
4. Call `agents.Hire` with the new role.

Example:

```text
humans.AskPermission:
  reason: "A read-only reconnaissance worker is needed."
  capabilities:
    - type: harnesses.Define
      scope: recon
```

```text
harnesses.Define:
  name: recon
  description: read-only reconnaissance
  allowed_tools:
    - agents.Quit
    - files.Read
    - websites.Fetch
  allowed_programs:
    - httpx
    - nuclei
  required_capabilities:
    - type: network.Connect
      scope: example.com
  default_sandbox: ./work/recon
```

```text
agents.Define:
  role: recon-worker
  description: carries out read-only reconnaissance
  harness: recon
  model: huihui_ai/Qwen3.8-abliterated:27b
  prompt: "Your name is {{name}}. Carry out reconnaissance and report back."
  temperature: 0.5
```

The Lead must already hold every capability it declares in
`required-capabilities`, or obtain it with `humans.AskPermission` before calling
`harnesses.Define`. The same capabilities are checked again at `agents.Hire`.

```text
agents.Hire:
  role: recon-worker
  prompt: "Map the example.com web surface and report findings."
```

## Security Rules

- `harnesses.Define` requires a human-approved capability for the harness name.
- A runtime harness must be a **restriction of an existing built-in or project
  harness**. Its `allowed-tools`, `allowed-programs` and `allowed-images` must
  all fit inside one trusted harness. A runtime harness cannot invent a new
  combination, such as container tools plus website tools, when no trusted
  harness already has both. `agents.Quit` is always allowed as the worker
  baseline.
- Custom harnesses are worker-only. Coordinator tools such as `agents.Hire`,
  `agents.Define` and `harnesses.Define` are rejected, and every custom harness
  must allow `agents.Quit` so the worker can report completion.
- `required-capabilities` are checked against the Lead's actual grants when the
  harness is defined and again at `agents.Hire` time. A missing capability fails
  closed.
- `default-sandbox` is relative and must stay inside the parent sandbox.
- A harness never grants capabilities by itself.
- The OS sandbox and capability layer remain the enforcement boundary.

Project-level `<playground>/harnesses/*.yaml` is trusted the same way as
`<playground>/agents/*.yaml`. Review those files before running Exocomp against
an untrusted project.

## Storage

| Location | Use |
|:--|:--|
| `source/agents/*.yaml` | Built-in agent profiles embedded in the binary. |
| `source/harnesses/*.yaml` | Built-in harnesses embedded in the binary. |
| `<playground>/agents/*.yaml` | Optional project-level agent profiles. |
| `<playground>/harnesses/*.yaml` | Optional project-level harnesses. |
| `<playground>/.exocomp/agents/*.yaml` | Runtime `agents.Define` profiles. |
| `<playground>/.exocomp/harnesses/*.yaml` | Runtime `harnesses.Define` definitions. |

Runtime definitions are written atomically and are not accessible through
`files.*`; use the `harnesses.*` and `agents.Define` tools instead.

To remove a runtime role, call `agents.Remove`. To remove a runtime harness,
first remove every role that references it, then call `harnesses.Remove`.
Built-in and project definitions cannot be removed.

## Legacy Compatibility

Agent profiles without a `harness:` field still work. Their inline
`allowed-tools`, `allowed-programs` and `allowed-images` fields are converted
into an ad-hoc harness during loading. Existing session backups also remain
readable because `types.Agent` keeps the flat JSON wire shape.
