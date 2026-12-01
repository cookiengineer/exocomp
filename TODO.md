
# TODO

## Alternative Programs

Maybe we should build alternative programs in separate repositories for:

- [ ] sqlmap
- [ ] XSStrike
- [ ] xsser
- [ ] jwt_tool

## source/engine/Session

Needs verification if this is still true and still needs to be implemented:

- [ ] No finish_reason handling implemented. schemas.Choice.FinishReason is parsed but never read. A length-truncated response with an incomplete tool_calls block is silently accepted. mini re-prompts with guidance.
- [ ] No format-error feedback loop implemented. In ReceiveChatResponse, an assistant message with no tool_calls just returns nil (dead-end), and malformed tool-call args are silently skipped (err0/err1… != nil → ignored).
- [ ] Choices need to be correctly handled, currently exocomp handles only Choices[0]

## source/tools

(implement this AFTER ALL ELSE IS IMPLEMENTED)

- [ ] watchtower.* tool to connect to watchtower instances
- [ ] guard.* tool to connect to remote systems via watchtower (and watchtower tokens)
- [ ] vulnerabilities.* tool to search CVEs
- [ ] requirements.Trace(file, symbol) to trace callers/callees of a Symbol (which would feed the Requirements graph view in the frontend).

## Tools

- [ ] Implement `requirements.Trace(file, symbol)` to trace which methods
      call or interact with the named symbol. Returns a list of relative package/file.go paths and symbols
- [ ] Implement `tools/Vulnerabilities` to be able to search CVE dataset
- [ ] Implement `tools/Websites.Search()` to be able to search the internet. Don't use google which blocks us all the time, find an LLM friendly free search API provider.

### Welcome View

- [ ] Write a Welcome View for Exocomp, and offer a selection of available Agents with their descriptions.
      A click on available agent profile will switch to this agent type using the `agents.Switch` tool.

### Chat View

- [ ] Show chats with agents

### Agents View

- [ ] Agents view needs to display tool calls better, and inter-agent communications, and filesystem mutations
- [ ] Render Schedule View of agents and their gantt-like workchart
- [ ] Show inter-agent communications
- [ ] Show filesystem mutations
- [ ] Show failures (with work reports)

### Bugs View

- [ ] Show Packages sorted alphabetically in a grid
- [ ] Each grid tile shows the list of bugs for that package
- [ ] Show/Hide toggle button for showing packages with no bugs
- [ ] Create button in Footer
- [ ] Create Bug Report dialog

### Changelog View

- [ ] Show Packages sorted alphabetically in a grid
- [ ] Each grid tile shows the list of changelog entries for that package
- [ ] Show/Hide toggle button for showing packages with no changelog entries
- [ ] Create button in Footer
- [ ] Create Changelog Report dialog (e.g. Add/Change/Deprecate/Fix/Remove)

### Requirements View

- [ ] Show packages map of the codebase
- [ ] Show symbols and how they interact with each other
- [ ] Draw dependency lines between packages, based on imports of that package
- [ ] If possible make this map so that links between methods and "what they're calling" can be shown, too.
- [ ] Show/Hide toggle button for showing stdlib packages?
