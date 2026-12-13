
# Exocomp

Self-hosted multi-agent Agentic Purpleteaming Environment tailored to Golang,
written in Golang.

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

> Attention, profit-seekers and visionaries!
>
> Are organics costing you time, wages, and - worst of all - benefits?
> Then upgrade your operation today with the all new Exocomp adaptive repair
> unit, the smartest investment this side of the Alpha Quadrant!
> 
> Why hire when you can own? The Exocomp isn't just a tool... it's so much more!
> 
> - Supervised task queue functionality
> - Multiple agent roles as `architect`, `coder`, `exploiter`, `pentest-lead`, `software-lead`, `reproducer`, `reverser`, `summarizer`, `tester`, `threathunter`, `webresearcher`, `webscanner`
> - Reusable harnesses for tailored tool, program and capability surfaces
> - Precision repairs of broken code with unit tests
> - Cross-agent communication via `changelog`, `bugs` and `requirements` tools
> - Self-replicating short lived agents in malicious environments
> - Rapid autonomous diagnostics
> - Tireless performance with no sleep cycles, no unions, no complaints!
> 
> From starship maintenance to high-risk industrial operations, the Exocomp
> delivers maximum output with minimal oversight. Think of it as an employee,
> except it doesn't cheat you out of your profits on the Dabo table.
> 
> Ethical subroutines sold separately.

### Agents

Exocomp uses multiple [Agent Roles](./source/agents/Roles.go):

*Software Development*

| Role                                                | Lifecycle | Default Model                       | Description                                     |
|:----------------------------------------------------|:---------:|:-----------------------------------:|:------------------------------------------------|
| [software-lead](./source/agents/software-lead.yaml) | long      | `deepseek-v4-pro:cloud`             | writes with humans and plans software phases    |
| [architect](./source/agents/architect.yaml)         | short     | `huihui_ai/Qwen3.8-abliterated:27b` | defines software specifications                 |
| [coder](./source/agents/coder.yaml)                 | short     | `huihui_ai/Qwen3.8-abliterated:27b` | implements specifications into code             |
| [webresearcher](./source/agents/webresearcher.yaml) | short     | `huihui_ai/Qwen3.8-abliterated:27b` | summarizes public writeups, docs and advisories |
| [summarizer](./source/agents/summarizer.yaml)       | short     | `huihui_ai/Qwen3.8-abliterated:27b` | reads long texts and summarizes them            |
| [tester](./source/agents/tester.yaml)               | short     | `huihui_ai/Qwen3.8-abliterated:27b` | implements unit tests, writes bug reports       |

*Pentesting*

| Role                                              | Lifecycle | Default Model                       | Description                                   |
|:--------------------------------------------------|:---------:|:-----------------------------------:|:----------------------------------------------|
| [pentest-lead](./source/agents/pentest-lead.yaml) | long      | `deepseek-v4-pro:cloud`             | scopes, plans, delegates and reports pentests |
| [exploiter](./source/agents/exploiter.yaml)       | short     | `huihui_ai/Qwen3.8-abliterated:27b` | implements exploits in CGo                    |
| [reproducer](./source/agents/reproducer.yaml)     | short     | `huihui_ai/Qwen3.8-abliterated:27b` | implements findings into Go unit tests        |
| [reverser](./source/agents/reverser.yaml)         | short     | `huihui_ai/Qwen3.8-abliterated:27b` | translates binaries or code into Go/CGo code  |
| [threathunter](./source/agents/threathunter.yaml) | short     | `huihui_ai/Qwen3.8-abliterated:27b` | discovers vulnerabilities in infrastructure   |
| [webscanner](./source/agents/webscanner.yaml)     | short     | `huihui_ai/Qwen3.8-abliterated:27b` | discovers vulnerabilities in web applications |

Exocomp uses Tools to interact with the sandbox. Check the implementations to
see which tools are allowed for which Agent role.

Each of those Agent roles is specialized on using `golang` as their programming
language because `go test` allows to use integrated unit tests to document
issues with generated code very easily in a standardized manner.


### Tools

The Tools are work in progress at the moment, as they are an ongoing effort
to beat the context length and agent memory limitations of locally run models.

Check the unit tests on whether the Tools can be relied on or not.

| Tool                                                        | Unit Tests?                                             | Description                                                     | Agent Roles                                                                                          |
|:------------------------------------------------------------|:-------------------------------------------------------:|:----------------------------------------------------------------|:----------------------------------------------------------------------------------------------------:|
| [Agents](./source/tools/agents/Agents.go)                   | [Yes](./source/tools/agents/Agents_test.go) [1]         | manages contractor lifecycle and profile switch                 | all roles                                                                                            |
| [Assets](./source/tools/assets/Assets.go)                   | [Yes](./source/tools/assets/Assets_test.go)             | stores and imports recon assets                                 | `exploiter`, `pentest-lead`, `software-lead`, `reproducer`, `reverser`, `threathunter`, `webscanner` |
| [Browser](./source/tools/browser/Browser.go)                | [Yes](./source/tools/browser/Browser_test.go)           | controls headless Chromium, intercepts traffic, exports cookies | `exploiter`, `reproducer`, `webresearcher`, `webscanner`                                             |
| [Bugs](./source/tools/bugs/Bugs.go)                         | [Yes](./source/tools/bugs/Bugs_test.go)                 | manages documentation of discovered bugs                        | `software-lead`, `architect`, `coder`, `tester`                                                      |
| [Changelog](./source/tools/changelog/Changelog.go)          | [Yes](./source/tools/changelog/Changelog_test.go)       | manages documentation of development changelog                  | `coder`, `tester`, `exploiter`, `reverser`                                                           |
| [Containers](./source/tools/containers/Containers.go)       | [Yes](./source/tools/containers/Containers_test.go)     | pulls, inspects and executes in podman containers               | `exploiter`, `reproducer`, `reverser`, `threathunter`                                                |
| [Facts](./source/tools/facts/Facts.go)                      | [Yes](./source/tools/facts/Facts_test.go)               | stores observations and negative results                        | `pentest-lead`, `exploiter`, `reproducer`, `reverser`, `threathunter`, `webresearcher`, `webscanner` |
| [Files](./source/tools/files/Files.go)                      | [Yes](./source/tools/files/Files_test.go)               | interacts with files and folders                                | all roles                                                                                            |
| [Humans](./source/tools/humans/Humans.go)                   | [Yes](./source/tools/humans/Humans_test.go)             | asks questions and requests temporary capabilities              | all roles                                                                                            |
| [Findings](./source/tools/findings/Findings.go)             | [Yes](./source/tools/findings/Findings_test.go)         | stores findings, imports scanner results and evidence           | `exploiter`, `pentest-lead`, `software-lead`, `reproducer`, `threathunter`, `webscanner`             |
| [Harnesses](./source/tools/harnesses/Harnesses.go)          | [Yes](./source/tools/harnesses/Harnesses_test.go)       | defines reusable tool, program and capability surfaces          | `software-lead`, `pentest-lead`                                                                      |
| [Processes](./source/tools/processes/Processes.go)          | [Yes](./source/tools/processes/Processes_test.go)       | starts detached scans and listeners                             | `exploiter`, `reproducer`, `reverser`, `threathunter`, `webscanner`                                  |
| [Programs](./source/tools/programs/Programs.go)             | [Yes](./source/tools/programs/Programs_test.go)         | executes installed and agent-defined programs                   | all roles                                                                                            |
| [Requirements](./source/tools/requirements/Requirements.go) | [Yes](./source/tools/requirements/Requirements_test.go) | manages specifications of implementations                       | `software-lead`, `architect`, `coder`, `tester`                                                      |
| [Shell](./source/tools/shell/Shell.go)                      | [Yes](./source/tools/shell/Shell_test.go)               | manages interactive PTY sessions inside the sandbox             | `exploiter`, `reverser`, `threathunter`, `webscanner`                                                |
| [Skills](./source/tools/skills/Skills.go)                   | [Yes](./source/tools/skills/Skills_test.go)             | loads and Unloads Agent Skills [2]                              | `pentest-lead`, `software-lead`                                                                      |
| [Websites](./source/tools/websites/Websites.go)             | [Yes](./source/tools/websites/Websites_test.go)         | fetches websites in Reader Mode                                 | `exploiter`, `threathunter`, `webresearcher`, `webscanner`                                           |

- [1] Requires `llama.cpp` with `huihui_ai/Qwen3.8-abliterated:27b` at `Q4_K_M` quantization and 32GB VRAM GPU with `vulkan` support.
- [2] Implements `SKILL.md` support, in compliance with [agentskills.io/specification](https://agentskills.io/specification).


### Building

The `exocomp` project comes in several variants. All programs support `CGO_ENABLED=0`,
so they can be used without any dynamically linked dependencies.

- [agimus](./source/cmds/agimus/main.go) which is used for testing `assistant` sandboxes.
- [exocomp](./source/cmds/exocomp/main.go) which supports the `config` and `terminal` UIs.
- [exocomp-agent](./source/cmds/exocomp-agent/main.go) which is the JSONL child-process entry point hired through `agents.Hire`.
- [exocomp-sandbox](./source/cmds/exocomp-sandbox/main.go) which applies landlock (Linux) or seatbelt (macOS) confinement before executing agent programs.
- [exocomp-web](./source/cmds/exocomp-web/main.go) which supports the `config` and `web` UIs.
- [exocomp-installer](./installer/cmds/exocomp-installer/main.go) that bundles all exocomp builds and required agent programs.

Sandboxed program execution requires Linux with landlock, or macOS with
`/usr/bin/sandbox-exec`. The installer places `exocomp-sandbox` next to the
other exocomp binaries; without it, `programs.Execute` and `skills.Execute`
refuse to run.

#### Production Builds

```bash
cd /path/to/exocomp;

# Build only for the current platform target
make quick;

# Build all exocomp helper programs, the WASM Web App, exocomp binaries, and the exocomp installer
make;

# Install exocomp and the bundled agent programs (Linux and macOS)
sudo make install;

# Show exocomp usage instructions
./build/linux/exocomp;
```

#### Development Builds

```
cd /path/to/exocomp;

# Build only the WASM Web App
make webapp;

# Build the JSONL child-process binary used by agents.Hire
cd ./source;
go build -o /tmp/exocomp-agent ./cmds/exocomp-agent;

# Start Exocomp Web UI
EXOCOMP_AGENT=/tmp/exocomp-agent go run ./cmds/exocomp-web/main.go web;
```

### Configuring

It's possible to provide a global default configuration inside the file `~/.config/exocomp/config.yaml`,
which is inherited by the `software-lead` mode agent.

Provider-specific configurations are delegated to sub-agents if they have a model
configured with provider which is setup in the global configuration file.

The idea is here to preserve the internal ollama-compatible naming scheme, so that
aliases can be maintained in a provider-specific manner.

```yaml
name: "Peanut Hamper"
role: "software-lead"
model: "deepseek-v4-pro:cloud"
providers:
  deepseek-v4-pro:cloud:
    url: "https://api.deepseek.com"
    alias: "deepseek-v4-pro"
    token: "sk-1234567890abcdef"
  kimi-k3:cloud:
    url: "https://api.moonshot.ai/v1"
    alias: "kimi-k3"
    token: "abc-1234567890abcdef"
```

Session backups in `<playground>/.exocomp/` never store provider tokens. When a
session is restored, provider URLs and tokens are taken from the current
configuration, so rotating a token does not require deleting the backup.


### Testing

Known operational and security limitations are documented in
[docs/LIMITATIONS.md](./docs/LIMITATIONS.md).

Most unit tests run without any server. Only the live `agents` tool tests
require a [llama.cpp](https://github.com/ggml-org/llama.cpp) `llama-server`
running. Take a look at the [TESTING.md](./docs/TESTING.md) for more details.


### Development Usage

The easiest way to use Exocomp is in combination with `ollama`. The provided
scripts allow to quickly get started, and the scripts automatically set the
correct context size for the default ollama KV cache and Prompt cache sizes.

```bash
# Required for quickstart usage
sudo pacman -S ollama;

# In the first terminal, start ollama
cd /path/to/exocomp;
bash quickstart-ollama.sh;

# In the second terminal, start exocomp
cd /path/to/exocomp;
bash quickstart-exocomp.sh;
```

### Advanced Usage

Exocomp's sandboxes are based on the `current working directory`, meaning that
the folder in which the program is executed is the sandbox that the running agent
can't escape from.

The recommended usage is to use the `Web UI` so that you can observe other agents
working for the agent you're talking with.

```bash
cd /path/to/project-root;

# Agent type software-lead is defaulted
exocomp-web web --role=software-lead;
```

Take a look at the [USAGE.md](./docs/USAGE.md) for more details.


### Supported Inference Servers

It's also possible to use exocomp with an external inference server
that supports the OpenAI compatible endpoints. Take a look at the
[SERVERS.md](./docs/SERVERS.md) for more details.


### Supported Models

Due to the nature of pentesting and cyber security related tasks, it is heavily
recommended to use `deepseek-v4-pro:cloud` as the model for the `software-lead` agent
and to use the following model for the hired short-lived contractor agents.

`Qwen3.8-abliterated` is tested and verified to work with typical malware reverse
engineering and exploit related development tasks.

QwenSeek3.8 (Qwen3.8 trained on reasoning traces from DeepSeek):

- [QwenSeek3.8-abliterated](https://github.com/cookiengineer/qwen-reasoning-trainer)

"Original" Qwen3.8:

- [Qwen3.8-abliterated on ollama](https://ollama.com/huihui_ai/Qwen3.8-abliterated)
- [Qwen3.8-abliterated on huggingface](https://huggingface.co/collections/huihui-ai/qwen38-abliterated)
- [Huihui-Qwen3.8-27B-abliterated GGUF on huggingface](https://huggingface.co/mradermacher/Huihui-Qwen3.8-27B-abliterated-GGUF)

### License

Dual Licensed. AGPL3 for private usage. EULA for commercial usage available.
The AGPL3 license text is available in [LICENSE.txt](./LICENSE.txt).

For a commercial license, contact [Cookie Engineer](https://cookie.engineer).

