# agentboot design

| Document | Scope |
|---|---|
| [agentboot-primitives.md](./agentboot-primitives.md) | The seven primitives (session, message, control, event, ask, state, tool): definitions, kinds, phases, decisions and rejected options. The only primitives document. |
| [agentboot-runtime.md](./agentboot-runtime.md) | How the primitives are implemented for Claude Code: resident process and pool, crash resume, insertion, live control, events, ask ledger, state, host tools, code layout. |
| [claude-code-mid-turn-injection.md](./claude-code-mid-turn-injection.md) | CLI fact: when a message written mid-turn reaches the model (probe: `claude/ref/inject-probe.py`). |
| [claude-code-slash-commands.md](./claude-code-slash-commands.md) | CLI fact: slash commands over stream-json (probes: `claude/ref/slash-command-*.py`). |

CLI facts and their spike scripts live in [`claude/ref/`](../claude/ref/README.md).
Host-side designs (Projects' worker loop, liveness, session commands, sandbox) stay in
the host repository, [tingly-box](https://github.com/tingly-dev/tingly-box); agentboot has
no sandbox concept (a host passes `ExecutionOptions.LaunchExtra` to its own `process.Factory`).
