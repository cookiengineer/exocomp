# Exocomp

Self-hosted, multi-agent environment for Go development and authorized
pentesting, written in Go. Agents run as sandboxed OS subprocesses and
cooperate through typed tool calls (`files.*`, `programs.*`, `findings.*`,
`agents.*`, etc) instead of freeform documents.

### Screenshots

| | |
|:--:|:--:|
| <img src="./docs/screenshot-01.png" width="100%" alt="software-lead summarizing verified findings"><br>**software-lead** summarizing verified findings | <img src="./docs/screenshot-02.png" width="100%" alt="webscanner saving evidence artifacts"><br>**webscanner** saving evidence artifacts and findings |
| <img src="./docs/screenshot-03.png" width="100%" alt="webscanner finalizing coverage"><br>**webscanner** finalizing asset coverage report | <img src="./docs/screenshot-04.png" width="100%" alt="reproducer exporting the verification report"><br>**reproducer** exporting PoC verification report |

### Features

<p align="center">
    <img width="128" height="128" src="https://raw.githubusercontent.com/cookiengineer/exocomp/master/docs/exocomp.png"/>
</p>

Quark on Deep Space 9, trying to sell you an Exocomp robot:

> Attention, profit-seekers! Are organics costing you time, wages, and - worst
> of all - benefits? Then upgrade your operation with the all new Exocomp
> adaptive repair unit: supervised task queues, tailored harnesses,
> self-replicating short-lived agents, unit-tested precision repairs, and
> tireless performance with no sleep cycles, no unions, no complaints!
>
> From starship maintenance to high-risk operations, the Exocomp delivers
> maximum output with minimal oversight. Ethical subroutines sold separately.

### Architecture

Four definitions carry the architecture:

- **Sandbox** answers *where* an agent may act. It is a real OS process with a
  distinct working directory, confined with landlock (Linux) or seatbelt (macOS).
- **Harness** answers *what an agent is wired to*. Allowed tools, programs,
  container images, required capabilities, default sandbox and execution limits.
- **Agent Profile** answers *how it behaves*: model, system prompt, temperature
  and the harness reference.
- **Blueprint store** loads the built-in catalogs plus project definitions
  (`<playground>/agents|harnesses/`) and runtime definitions
  (`<playground>/.exocomp/agents|harnesses/`).

The coordinator role (`software-lead` or `pentest-lead`) hires workers with
`agents.Hire`. Every worker is a real `exocomp-agent` subprocess with its own
sandbox. Parent and child exchange line-delimited JSON on `stdin`/`stdout`.

Runtime roles and harnesses are created with `agents.Define` and `harnesses.Define`,
and a custom harness must be a restriction of an existing built-in or project harness.

All programs, shells and skills run through `exocomp-sandbox`. If the platform
sandbox is unavailable, execution fails. Filesystem and network capabilities are
temporary, granted by the human, and never written to config or session backups.

See [ARCHITECTURE.md](./docs/ARCHITECTURE.md) for the process tree, confinement
policy and state stores.

### Agents

| Role                                                | Type        | Default Model                       | Description                                              |
|:----------------------------------------------------|:-----------:|:------------------------------------|:---------------------------------------------------------|
| [software-lead](./source/agents/software-lead.yaml) | coordinator | `deepseek-v4-pro:cloud`             | writes with humans and plans software project phases     |
| [pentest-lead](./source/agents/pentest-lead.yaml)   | coordinator | `deepseek-v4-pro:cloud`             | scopes, plans, delegates and reports authorized pentests |
| [architect](./source/agents/architect.yaml)         | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | defines software specifications                          |
| [coder](./source/agents/coder.yaml)                 | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | implements specifications into Go code                   |
| [tester](./source/agents/tester.yaml)               | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | implements unit tests, writes bug reports                |
| [webresearcher](./source/agents/webresearcher.yaml) | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | researches writeups, documentation and advisories        |
| [summarizer](./source/agents/summarizer.yaml)       | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | summarizes long texts and conversations                  |
| [exploiter](./source/agents/exploiter.yaml)         | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | implements exploits in CGo code                          |
| [c2-operator](./source/agents/c2-operator.yaml)     | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | operates authorized C2 implants, tasks and routing       |
| [reproducer](./source/agents/reproducer.yaml)       | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | reproduces findings as Go unit tests and PoCs            |
| [reverser](./source/agents/reverser.yaml)           | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | translates binaries or code into Go/CGo code             |
| [threathunter](./source/agents/threathunter.yaml)   | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | discovers vulnerabilities in infrastructure              |
| [webscanner](./source/agents/webscanner.yaml)       | worker      | `huihui_ai/Qwen3.8-abliterated:27b` | discovers vulnerabilities in web applications            |

The tool, program and container-image surface of each agent lives in the
[harnesses](./source/harnesses) package, not in the agent role.

See [HARNESSES.md](./docs/HARNESSES.md) for details on the manifest fields,
runtime definitions and security rules.

### Building

All programs build with `CGO_ENABLED=0`.

- [agimus](./source/cmds/agimus/main.go) is the minimal assistant for sandbox testing.
- [exocomp](./source/cmds/exocomp/main.go) is the TTY frontend (`config`, `terminal`).
- [exocomp-web](./source/cmds/exocomp-web/main.go) is the web frontend and REST API (`config`, `web`).
- [exocomp-agent](./source/cmds/exocomp-agent/main.go) is the JSONL child process spawned by `agents.Hire`.
- [exocomp-sandbox](./source/cmds/exocomp-sandbox/main.go) applies landlock or seatbelt before executing a program.
- [exocomp-installer](./installer/cmds/exocomp-installer/main.go) bundles the binaries and agent programs.

```bash
cd /path/to/exocomp;

# Host-platform binaries and the WASM web app
make quick;

# All platforms, bundled programs and the installer
make;

# Install into /usr/local/bin and /opt/exocomp-programs/bin
sudo make install;

./build/linux/exocomp;
```

Sandboxed execution needs Linux with landlock, or macOS with `/usr/bin/sandbox-exec`.
The installer places `exocomp-sandbox` next to the other binaries.

### Quickstart

The quickstart scripts start `ollama` with a context size matched to available memory,
then run Exocomp against its backend:

```bash
# Required for quickstart usage
sudo pacman -S ollama;

# First terminal
cd /path/to/exocomp;
bash quickstart-ollama.sh;

# Second terminal
cd /path/to/exocomp;
bash quickstart-exocomp.sh;
```

### Usage

The current working directory is the sandbox and cannot be escaped. The recommended
entry point is the web UI, so hired agents can be watched while they work:

```bash
cd /path/to/project;

# Web frontend
exocomp-web web --role=software-lead;

# or the TTY frontend
exocomp terminal --role=architect;
```

Usage flags:

- `--name` defines the Agent's name
- `--role` defines the Agent's role
- `--model` defines the LLM model
- `--temperature` defines the LLM inference temperature
- `--prompt` defines the system prompt
- `--playground` defines the shared project folder
- `--sandbox` defines the sandboxed worker folder
- `--url` defines the OpenAI API backend URL
- `--debug` enables debugging mode

The `--sandbox` must be equal to or inside `--playground`.
See [USAGE.md](./docs/USAGE.md) for details.

### Configuring

Global defaults live in `~/.config/exocomp/config.yaml` and are inherited by the
coordinator. Provider keys are local aliases, so several providers can coexist:

```yaml
name: "Peanut Hamper"
role: "software-lead"
model: "deepseek-v4-pro:cloud"
providers:
  deepseek-v4-pro:cloud:
    url: "https://api.deepseek.com"
    alias: "deepseek-v4-pro"
    token: "sk-1234567890abcdef"
```

Session backups never store provider tokens. On restore, URLs and tokens are
read from the current configuration, so rotating a token does not require
deleting the backup.

Exocomp speaks the OpenAI-compatible API. See [SERVERS.md](./docs/SERVERS.md)
for llama.cpp, ollama and vLLM setup.

`deepseek-v4-pro:cloud` is recommended for coordinators and `Qwen3.8-abliterated` is recommended
for workers. Both are tested successfully for exploit and reverse-engineering work.

### Documentation

| Document                                  | Contents                                                                    |
|:------------------------------------------|:----------------------------------------------------------------------------|
| [ARCHITECTURE.md](./docs/ARCHITECTURE.md) | Process tree, sandboxing, state stores, JSONL protocol, utility ownership   |
| [HARNESSES.md](./docs/HARNESSES.md)       | Harness and agent profiles, blueprints, runtime definitions, security rules |
| [TOOL_CALLS.md](./docs/TOOL_CALLS.md)     | Tool-call lifecycle, blocking calls, contractor questions                   |
| [USAGE.md](./docs/USAGE.md)               | Frontends, flags, multi-agent usage, browser and processes                  |
| [API.md](./docs/API.md)                   | REST API of the web frontend                                                |
| [SERVERS.md](./docs/SERVERS.md)           | llama.cpp, ollama and vLLM setup                                            |
| [TOOLCHAIN.md](./docs/TOOLCHAIN.md)       | Build, test, lint, packaging and bundled programs                           |
| [C2.md](./docs/C2.md)                     | Self-hosted C2 daemon, implants, droppers, capabilities and routing         |
| [TESTING.md](./docs/TESTING.md)           | Unit, end-to-end and live agent test suites                                 |
| [CODESTYLE.md](./docs/CODESTYLE.md)       | Linter-enforced code style                                                  |
| [LIMITATIONS.md](./docs/LIMITATIONS.md)   | Known operational and security limitations                                  |

### License

Dual Licensed. AGPL3 for private usage. EULA for commercial usage available.
The AGPL3 license text is available in [LICENSE.txt](./LICENSE.txt).

For a commercial license, contact [Cookie Engineer](https://cookie.engineer).
