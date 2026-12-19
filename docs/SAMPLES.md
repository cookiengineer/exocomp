# Samples

The `samples.*` tool stores immutable malware samples, derived artifacts and
typed analysis records under `<playground>/.exocomp/samples/`. It is a static
sample and knowledge store, not a detonation environment.

## Store Layout

| Path | Purpose |
|:--|:--|
| `.exocomp/samples/index.json` | Sample summaries for listing, searching and SHA-256 deduplication. |
| `.exocomp/samples/<sample-id>/sample.json` | Immutable sample identity, artifact records and typed analysis entries. |
| `.exocomp/samples/objects/<sha256>` | Content-addressed immutable file data shared by samples and artifacts. |

Writes use an advisory lock and atomic file replacement so agents sharing a
playground can read and update the store safely. Tool results never return raw
artifact content. `Export` copies data into the sandbox and reports the path,
SHA-256 and size.

## Sample Registration

`samples.Register` imports a sandbox file into the object store, computes its
SHA-256 and size, detects a basic format (`pe`, `elf`, `macho`, `zip`, `gzip`,
`pdf`, `text` or `unknown`) and records a provenance scope, family,
classification, tags and optional asset/finding links. Registering the same
bytes again returns the existing sample ID.

The original bytes are always stored as artifact kind `original`. Hashes, size
and stored bytes are immutable. `samples.UpdateSample` changes only mutable
metadata.

## Artifacts

`samples.AddArtifact` stores a derived file with a typed kind and optional
parent artifact for lineage:

`original`, `unpacked`, `formatted`, `configuration`, `disassembly`,
`metadata`, `pcap`, `trace`, `filesystem_diff`, `process_tree`,
`memory_snapshot`, `yara`, `sigma`, `poc`, `report`, `implant`, `dropper`,
`shellcode`, `c2_profile`, `other`.

Identical content is deduplicated in the object store. Adding the same content
with the same kind and parent returns the existing artifact ID. Artifact records
are immutable.

## Typed Analysis

Analysis is stored as schema-based records instead of free-form notes. Each
record has a stable ID, confidence (`observed`, `inferred` or `unverified`),
timestamps and validated artifact or entry references.

| Entry | Methods | Main fields |
|:--|:--|:--|
| Summary | `SetSummary` | Summary text and confidence. |
| Behavior | `AddBehavior`, `UpdateBehavior` | Category, title, description, trigger, preconditions, artifact and TTP links. |
| IOC | `AddIOC`, `UpdateIOC` | Type, value, context, confidence, tags and artifact links. |
| TTP | `AddTTP`, `UpdateTTP` | ATT&CK technique ID (`T####` or `T####.###`), name, description, behavior and artifact links. |
| Configuration | `AddConfiguration`, `UpdateConfiguration` | Category (`config`, `c2`, `protocol`, `crypto`, `other`), name, description, string fields and artifact links. |
| Exploit | `AddExploit`, `UpdateExploit` | Kind (`exploit` or `technique`), title, description, trigger, preconditions, primitive class, behavior and artifact links. |
| Detection | `AddDetection`, `UpdateDetection` | Format (`yara`, `sigma`, `other`), title, description and rule artifact link. The artifact kind must match the format. |
| Limitation | `AddLimitation`, `UpdateLimitation` | Description, impact, confidence and artifact links. |

`samples.GetAnalysis` returns the complete typed analysis document as JSON.
`samples.Get` returns the sample including artifacts and analysis. `samples.List`
and `samples.Search` return compact sample summaries.

Detection rule content is stored as a `yara`, `sigma` or `other` artifact and
referenced by ID. Rule execution and validation are intentionally deferred to
the execution environment work.

## Static Inspection

`samples.Inspect` inspects the original artifact or a named derived artifact
without executing it. It verifies the stored SHA-256 and size, then returns:

- basic file metadata and entropy
- PE headers, sections, imports, imported libraries and security flags
- ELF headers, sections, program headers, imported libraries and symbols
- Mach-O headers, sections, imports and symbols

Inspection uses Go's `debug/pe`, `debug/elf` and `debug/macho` packages. Parsing
is bounded to 4 MiB per section for entropy, and long symbol/library lists are
truncated with a warning. Unsupported or malformed formats return basic
metadata plus parser warnings.

## Export

`samples.Export` supports four types:

- `sample`: copies the original sample into the sandbox
- `artifact`: copies one stored artifact into the sandbox
- `analysis`: writes the typed analysis document as JSON
- `report`: writes a Markdown report or a JSON report of the full sample record

Exports reject paths inside `.exocomp`. Report contents are generated from the
typed records and include artifact hashes and lineage.

## Role Access

| Role | Access |
|:--|:--|
| `reverser` | Full `samples.*` surface: registration, artifact storage, inspection, export, typed analysis methods and lookup. |
| `reproducer` | `Get`, `List`, `Search`, `GetAnalysis`, `ListArtifacts`, `Inspect`, `Export`, `AddArtifact` and `UpdateSample`. |
| `exploiter` | `Get`, `List`, `Search`, `GetAnalysis`, `ListArtifacts`, `Inspect`, `Export`, `AddArtifact` and `UpdateSample`. |
| `pentest-lead` | Read-only lookup: `List`, `Get`, `Search`, `GetAnalysis` and `ListArtifacts`. |
| `software-lead` | Read-only lookup: `List`, `Get`, `Search`, `GetAnalysis` and `ListArtifacts`. |
| Other roles | No `samples.*` access. |

The reproducer and exploiter can store PoC or reproduction artifacts and link
findings to a sample, but cannot modify the reverser's typed analysis entries.
The lead coordinators cannot register, export, inspect or modify sample state.

## Scope and Safety Boundary

The sample store records and inspects files only. It does not execute samples,
run detection rules, capture traffic, or manage containers or networks. Future
detonation and observation tools should register their output as artifacts using
the existing artifact kinds (`pcap`, `trace`, `filesystem_diff`, `process_tree`,
`memory_snapshot`, `yara`, `sigma`, `poc`) and attach typed analysis entries.
