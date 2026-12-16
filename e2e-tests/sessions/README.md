# Session Fixtures

The folders in this directory are complete recovery fixtures for the Web UI.
They contain a coordinator session, hired agents, and tool state so the data
views can be exercised without running agents or a model first.

- `development/` uses a `software-lead` coordinator and contains bug reports,
  changelog entries, requirements, development agents, and a mockup malware
  samples dataset under `.exocomp/samples/`.
- `pentest/` uses a `pentest-lead` coordinator and contains assets, facts,
  findings with evidence, and pentest agents.

Both fixtures are used by the Web UX tests. Tests copy the fixture workspace
into a temporary directory before starting the server, because shutting down a
session writes recovery state back into `.exocomp`.

## Manual usage

Copy a fixture to a temporary directory and start the Web UI against it:

```bash
cp -r e2e-tests/sessions/development/workspace /tmp/exocomp-development
go -C source run ./cmds/exocomp-web web \
  --role=software-lead \
  --model=mock-model \
  --playground=/tmp/exocomp-development \
  --sandbox=/tmp/exocomp-development
```

For the pentest fixture:

```bash
cp -r e2e-tests/sessions/pentest/workspace /tmp/exocomp-pentest
go -C source run ./cmds/exocomp-web web \
  --role=pentest-lead \
  --model=mock-model \
  --playground=/tmp/exocomp-pentest \
  --sandbox=/tmp/exocomp-pentest
```

Open `http://localhost:3000/` in a browser and use the header navigation to
inspect the views. No model requests are made while only browsing the restored
datasets.
