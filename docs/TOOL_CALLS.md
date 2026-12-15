# Tool Calls

A tool call is an exchange between the model and
[engine.Session](../source/engine/Session.go). Tool names are always
`namespace.Method` (for example `files.Read` or `agents.Wait`) in stored chat
history, tool results and both UIs. Provider-specific adapter transforms only
apply to detached outbound requests and inbound responses.

## 1. Assistant Requests a Tool Call

The model returns an assistant message with one or more `tool_calls`:

```json
{
    "role": "assistant",
    "content": "Let me read the file first",
    "tool_calls": [{
        "id": "call_0",
        "type": "function",
        "function": {
            "name": "files.Read",
            "arguments": {
                "path": "./utils/Parse.go"
            }
        }
    }]
}
```

`arguments` is a JSON object whose keys match the tool schema. `id` links the
result back to this call.

## 2. Session Executes the Call

[Session.ReceiveChatResponse](../source/engine/Session.go) passes each entry to
`CallTool(id, namespace, method, arguments)`. `CallTool` resolves the namespace
through `Session.GetTool`, canonicalizes the method against the tool's
registered schema names (`ReadSymbol`, `read_symbol` and `Readsymbol` all map to
the same method), and calls `Tool.Call(canonicalMethod, arguments)`.

Tool implementations live below [`source/tools`](../source/tools/).

## 3. Session Appends the Tool Result

The result or an `Error: ...` string is appended as a `tool` message with the
same `tool_call_id` and `tool_name`:

```json
{
    "role": "tool",
    "content": "files.Read: File \"./utils/Parse.go\" contents\npackage utils\n\nfunc Parse(...) { ... }",
    "tool_call_id": "call_0",
    "tool_name": "files.Read"
}
```

A failure uses a short, deterministic message:

```text
files.Read: File "./x.go" does not exist.
```

## 4. Assistant Continues

The model receives the tool message and responds with its next action or
answer. A user message can follow at any point.

## Blocking Calls

These calls block inside `CallTool` until an external event resolves them:

| Tool | Waits for |
|:-----|:----------|
| `agents.Wait` | One or all named hired agents to finish, or the timeout to expire. |
| `humans.Ask` | A free-form answer. |
| `humans.Choose` | One selected choice. |
| `humans.AskPermission` | A capability decision. |

All other tools return immediately.

## Contractor Questions

Contractors cannot write to the Lead's transcript directly. When a contractor
calls `humans.Ask`, `humans.Choose` or `humans.AskPermission`, the child emits a
`types.Question:<json>` line. The parent `agents` tool stores it and
`agents.Wait` returns the question together with its `QuestionID`.

The Lead asks the human through its own `humans.*` tools and then calls
`agents.Answer(name, question_id, answer, capabilities?)`. The parent writes a
`types.Answer:<json>` line to the child stdin and the blocked child question
resumes. Permission questions forward the human-approved capability subset;
`agents.Answer` validates that the subset was requested by the child and is
already granted to the Lead.

The child emits `types.QuestionDone:<json>` if a question expires before it is
answered. The parent clears the pending question and `agents.Wait` stops
reporting it.

## Harness and Agent Definitions

A harness is the tool, program and capability surface. An agent profile binds a
harness to a model, system prompt and temperature.

The Lead defines a custom worker in four steps:

1. `humans.AskPermission` for a `harnesses.Define` capability scoped to the
   harness name.
2. `harnesses.Define` with the allowed tools, programs, images, required
   capabilities and optional default sandbox.
3. `agents.Define` with the role, description, harness, model, prompt and
   temperature.
4. `agents.Hire` with the new role and task prompt.

`harnesses.Define` rejects coordinator tools, requires the new surface to be a
restriction of an existing built-in or project harness, and requires the Lead to
already hold every declared `required-capabilities` entry. A runtime harness
cannot invent a broader tool, program or image combination. `agents.Define`
rejects coordinator roles, built-in role names, and harnesses that contain
coordinator tools. `agents.Hire` revalidates runtime harnesses and fails closed
when the harness requires capabilities the Lead does not hold. Remove runtime
roles with `agents.Remove`; remove a runtime harness with `harnesses.Remove`
after every role that references it is gone. See [HARNESSES.md](./HARNESSES.md).

## Sanitized Tool Errors

Tool errors are sanitized before they reach the model. See
[Tool Error Message Sandboxing](./ARCHITECTURE.md#tool-error-message-sandboxing).
A failing tool uses a relative path and a fixed message instead of the raw Go
error, so absolute paths, temp directories, executable paths and DNS/IP details
are not exposed.
