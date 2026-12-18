
# TODO

## C2 Follow-ups

- [ ] EICAR and EDR detection test fixtures (authorized engagement validation)
- [ ] TinyGo implant build spike and smaller stripped templates
- [ ] Interactive shell sessions over C2 streams
- [ ] Windows and macOS implant targets

## Alternative Programs

Maybe we should build alternative programs in separate repositories for:

- [ ] https://github.com/mandiant/gopacket
- [ ] https://github.com/cerberauth/jwtop
- [ ] https://github.com/cookiengineer/gosql
- [ ] https://github.com/miglen/wafgo
- [ ] https://github.com/Escape-Technologies/goctopus
- [ ] https://github.com/Hackmanit/TInjA
- [ ] https://github.com/praetorian-inc/brutus
- [ ] https://github.com/BishopFox/cloudfox


## Implement CLI Programs in separate projects

- [ ] Needs rewrite as a Go CLI program (and remove the Web UI) https://github.com/JoshuaMart/WebSec0
- [ ] Write xsstrike alternative


## source/engine/Session

Needs verification if this is still true and still needs to be implemented:

- [ ] No finish_reason handling implemented. schemas.Choice.FinishReason is parsed but never read. A length-truncated response with an incomplete tool_calls block is silently accepted. mini re-prompts with guidance.
- [ ] Choices need to be correctly handled, currently exocomp handles only Choices[0]

## source/tools

(implement this AFTER ALL ELSE IS IMPLEMENTED)

- [ ] watchtower.* tool to connect to watchtower instances
- [ ] guard.* tool to connect to remote systems via watchtower (and watchtower tokens)
- [ ] vulnerabilities.* tool to search CVEs

## Tools

- [ ] Implement `requirements.Trace(file, symbol)` to trace which methods call or interact with the named symbol. Returns a list of relative package/file.go paths and symbols
- [ ] Implement `tools/Vulnerabilities` to be able to search CVE dataset
- [ ] Implement `tools/Websites.Search()` to be able to search the internet. Don't use google which blocks us all the time, find an LLM friendly free search API provider.

### Findings View

- [ ] Show full finding details including evidence, reproduction, impact and remediation.
      The current `/api/session/findings` endpoint only returns finding summaries.
