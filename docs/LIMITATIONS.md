# Limitations

## Playground agent role overrides

Exocomp loads role templates from `<playground>/agents/*.yaml` at session
startup. A file whose `role` matches a built-in role replaces the embedded
template with the same role name.

This is intentional: project profiles can override the built-in prompt, model,
temperature and harness reference. Profiles without a `harness` field still use
their inline allowed tools, programs and images to synthesize an ad-hoc harness.
The override is only validated structurally by `types.Agent.Validate`. It is
**not** checked against a safety allowlist, and it can change which harness
surface the role uses.

Consequences:

- A playground containing an `agents/` directory can change how the Lead and
  its contractors behave.
- In a penetration test, the playground may contain files originating from the
  target or another untrusted source. Review `<playground>/agents/*.yaml`
  before running Exocomp against such a playground.
- Only use playgrounds with an `agents/` directory when you trust every file in
  that directory, or move custom role templates to a trusted location outside
  the untrusted project.

## Runtime harness definitions

`harnesses.Define` can create a restricted tool and program surface at runtime.
It is gated by a human-approved `harnesses.Define` capability scoped to the
harness name, but the human approves the capability, not every individual tool
in the definition. Runtime harnesses must be a restriction of an existing
built-in or project harness: they cannot invent a new tool, program or image
combination that no trusted harness already provides. This bounds the surface
but does not replace reviewing `harnesses.Get` output when the Lead is working
in an untrusted environment.

Custom harnesses are worker-only. Coordinator tools such as `agents.Hire`,
`agents.Define` and `harnesses.Define` are rejected. A custom harness cannot
override a built-in harness name.

Project-level `<playground>/harnesses/*.yaml` is trusted like
`<playground>/agents/*.yaml`. Only use a playground with those folders when you
trust every file inside them.

## Capability delegation

Only the Lead can obtain new capabilities through `humans.AskPermission`. The
Lead can pass an already-granted capability subset to a contractor through
`agents.Hire`. Contractors may request a capability through their proxied
`humans.AskPermission`; the Lead asks the human and forwards the approved
capability subset with `agents.Answer`.

The OS sandbox cannot enforce a network host or CIDR scope on arbitrary
programs. A granted `network.Connect` capability enables egress for all
sandboxed programs in that session. Host/CIDR scope is enforced only by
`websites.*`; role prompts and `assets.Scope` provide the policy boundary for
raw programs.

## Context compaction

Compaction is lossy: older messages are represented by a structured summary
checkpoint while the full transcript remains stored locally. Compaction cannot
create room when fixed instructions and tool schemas alone exceed the model
window. Provider context windows must be declared with `context_length` when
they are not discoverable through the local `/models` endpoints. Background
compaction and provider-native encrypted compaction are not implemented.
Automatic recovery retries a context-length rejection once; a second rejection
is returned as an error.

## C2 daemon and implant routing

- `c2.Operate` grants operational control for one asset and implies persistence
  permission for that asset unless the capability model is tightened later.
- `network.Lateral` is enforced for traffic that goes through the C2 daemon or
  local SOCKS proxy. It does not by itself grant sandbox network access; CLI
  tools also need `network.Connect` for the local proxy address. Because the OS
  sandbox is all-or-nothing, raw programs granted network access are not
  restricted to the proxy.
- C2 server keys, admin credentials and implant registry data are persisted
  under `.exocomp/c2/`. Protect the playground directory accordingly.
- ACME/autocert requires reachable domains and ports (typically 443) from the
  public internet to the daemon host.

## Other known limitations

- The tester role has `files.Write` and is therefore trusted by prompt, not by a
  path-level capability, to write only test files. The same applies to the
  reproducer and other roles that can write inside their sandbox.
- `files.Read`, `files.List`, `files.Search`, `requirements.List`, `bugs.List`
  and `changelog.List` do not impose a fixed output-size limit.
- The dot-to-underscore tool-name adapter currently detects DeepSeek and local
  servers explicitly. Other OpenAI-compatible providers may require the same
  transformation.
- `finish_reason` truncation and malformed tool-call arguments are still
  reported in `TODO.md`; a truncated tool call can strand the next request.
