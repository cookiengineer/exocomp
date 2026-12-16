# Usage

The user-facing entry points are:

| Binary | Modes | Interface |
|:-------|:------|:----------|
| `exocomp` | `config`, `terminal` (aliases `tty`, `term`) | TTY frontend |
| `exocomp-web` | `config`, `web` | Web frontend on port `3000` |
| `exocomp-agent` | flags only | Line-delimited JSON over `stdin`/`stdout`; no UI |

Common flags are parsed by [`cli.ParseConfig`](../source/utils/cli/ParseConfig.go):
`--name`, `--role`, `--model`, `--temperature`, `--prompt`, `--playground`,
`--sandbox`, `--url` and `--debug`.

`--sandbox` must be equal to or below `--playground`. Both default to the
current working directory. `--temperature` accepts `0.1` through `1.0`.
`--debug` works as a bare flag or as `--debug=true`.

## Single-Agent Usage

```bash
exocomp terminal --role=architect --model="codestral:22b" --temperature=0.5;
exocomp-web web --role=software-lead --model="codestral:22b" --temperature=0.7;
```

The default role is `software-lead`. For authorized pentest engagements use
`--role=pentest-lead`; that role scopes the engagement, hires the pentest
contractors, records findings and facts, and exports the final report.

## Multi-Agent Usage

The software-lead can hire contractor subprocesses through the
[Agents](../source/tools/agents/Agents.go) tool. Every child runs
`exocomp-agent` with its own sandbox and inherits the parent's playground.

```text
software-lead        sandbox /path/to/project                 playground /path/to/project
|-> architect  sandbox /path/to/project                 playground /path/to/project
|-> coder      sandbox /path/to/project/utils           playground /path/to/project
|-> tester     sandbox /path/to/project/utils           playground /path/to/project
|-> coder      sandbox /path/to/project/cmds/fibonacci  playground /path/to/project
```

The software-lead spawns the children behind the scenes:

```bash
cd /path/to/project;
exocomp-web web --role=software-lead;

# child processes
exocomp-agent --role="architect" --playground="/path/to/project" --sandbox="/path/to/project" --prompt="Implement a utils package and specify the CalculateFibonacci method signature.";
exocomp-agent --role="coder" --playground="/path/to/project" --sandbox="/path/to/project/utils" --prompt="Implement a public method called CalculateFibonacci(step int) int that calculates the fibonacci numbers.";
exocomp-agent --role="tester" --playground="/path/to/project" --sandbox="/path/to/project/utils" --prompt="Implement the unit tests for the CalculateFibonacci method.";
exocomp-agent --role="coder" --playground="/path/to/project" --sandbox="/path/to/project/cmds/fibonacci" --prompt="Implement a main.go that calculates fibonacci numbers. Use the first CLI parameter as the step or sequence argument.";
```

In the TTY frontend, the left sidebar lists the software-lead and every hired agent.
`Ctrl+Up/Down` switches the displayed history and `Alt+Up/Down` scrolls the
transcript. The composer follows the selected agent, so a hired agent can be
helped manually. Messages sent while it is busy are queued behind its current
request. `agents.Fire` is the hard stop.

The software-lead looks for `exocomp-agent` next to its own binary first, then on
`PATH`. Set `EXOCOMP_AGENT` to override the lookup during development.

### Bundled Programs and PATH

Packaged installations and `make install` place the bundled agent programs
under `/opt/exocomp-programs/bin`. The `exocomp`, `exocomp-agent`,
`exocomp-web` and `agimus` binaries prepend that directory to the process
`PATH` at startup. The
change applies only to the exocomp process and its children; it does not modify
the user's login shell or the system-wide `PATH`.

Set `EXOCOMP_PROGRAMS` to override the directory, for example when running a
development build:

```bash
EXOCOMP_PROGRAMS="$PWD/build/cache/linux/amd64" exocomp terminal;
```

The override is used only when the directory exists. If `EXOCOMP_PROGRAMS` is
unset, the default is `/opt/exocomp-programs/bin`. If the selected directory
does not exist, `PATH` is left unchanged.

## Context Compaction

Long sessions compact automatically before the active conversation approaches
the model context window. Type `/compact` in the TTY or web chat prompt to
compact manually (or `POST /api/session/compact` in the web API).

Compaction settings live in the config file:

```yaml
compaction:
  auto: true
  keep: 20k
  buffer: "15%"
  model: ""
providers:
  deepseek-v4-pro:cloud:
    context_length: 128k
```

`keep` and `context_length` accept plain token counts or suffixes such as `20k`
or `1M`. `buffer` accepts a percentage or token count. Hosted providers should
set `context_length` so automatic compaction knows the model window; local
llama.cpp, Ollama and vLLM servers are discovered through `/models`. Set
`compaction.auto: false` to disable automatic pre-request compaction and
context-overflow recovery; manual `/compact` still works. The full transcript
remains visible and recoverable; earlier messages are summarized into a
checkpoint while a recent raw tail is kept for exact detail.

## Browser and Session Usage

The `browser` tool requires a locally installed Chromium. It opens headless
browser sessions over the Chrome DevTools protocol and can exchange cookies with
CLI tools:

```text
browser.Open(url="https://target.example/login")
browser.Type(session_id, "#user", "admin")
browser.Type(session_id, "#pass", "secret", submit=true)
browser.CookiesExport(session_id, "./work/sessions/target.cookies.txt")
programs.Execute("curl", ["-b", "./work/sessions/target.cookies.txt", "https://target.example/admin"])
```

`browser.Request` uses the same browser cookie jar and User-Agent for structured
HTTP requests. Use `browser.Network` to see the requests the page made.

## Long-Running Processes

Use `processes.Start` for scans and listeners that outlive the current agent. Use
`processes.Logs` to read output and `processes.Stop` to terminate the process group. Short
commands belong in `programs.Execute`; interactive sessions belong in `shell.*`.
