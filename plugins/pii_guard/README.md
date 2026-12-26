# Keep recognizable sensitive data out of model requests

`pii_guard` checks tool-result text for high-confidence PII and secret patterns
before the next request reaches the configured model provider. It runs entirely
inside Torana: there is no scanner model, network destination, credential, or
clean-result cache to configure.

Use this as your first plugin when you do not already have a local model
endpoint. If you do, the model-backed [`pii`](../pii/README.md) guard adds
contextual checks. For broader protection, run both: put `pii_guard` first so
obvious matches become value-free tool errors, then let `pii` scan the remaining
tool output, including failed commands and tool errors that may contain secrets.

[All plugins](../../README.md#choose-a-plugin) · [Source](main.go) ·
[Manifest](plugin.json) · [Settings schema](schema.json)

## Install

Start [Torana](https://github.com/torana-edge/torana-edge/blob/main/docs/QUICKSTART.md)
first. Commands use `torana` on PATH; use `./torana` from a source checkout.
The CLI discovers your running instance and its plugin directory. Use `--dir`
only when deliberately targeting a different plugin directory.

```bash
torana plugin install pii_guard
torana plugin inspect pii_guard
```

Installation downloads a verified release; no Git or Go needed. It never
approves or enables the bundle.
Open Torana's local control plane, select **pii_guard**, review the inspected
digest and permissions, then choose **Approve and enable**. It requests
only the permissions needed to read its allowlist, replace affected tool
results, remember those replacements across restarts, and serve safe explanations.

## Try it safely

Create a file containing an obviously synthetic credential:

```text
PAYMENT_API_KEY=sk_test_torana_demo_not_a_real_key_123
```

Ask your coding harness to read that file. The harness executes the read
locally; when it prepares the follow-up containing the tool result, Torana
replaces that result with a value-free tool error before the configured
provider receives it. The model can acknowledge the error, skip the affected
lines, or ask for a narrower read instead of losing the whole conversation.

The message reports only a category and line number. It never repeats the
matched value. Torana persists the safe replacement—not the original
content—so later turns, resumed conversations, and restarts remain protected.
Only the newest tool-result batch is scanned; historical output is changed
only when replaying a decision the plugin already made.

## Ask why a result was protected

With Torana's MCP connection configured, your harness can discover and call
`pii_guard.redaction.explain_last`. It returns the categories and line numbers
from the last newly protected tool result in its bound session, with at most
20 findings and a `truncated` flag. Line numbers are relative to the tool-result
text, not necessarily a file's original line numbers.

The explanation contains no matched values, filenames, tool names, or original
output. `found: false` means no explanation has been recorded for that session;
it does not mean the conversation is free of sensitive data. Historical replay
does not overwrite the latest explanation. Side threads sharing a session share
this last-result summary; it is not a guessed current-thread result.

Reinstalling this version creates a new bundle digest. Review and approve it
again to enable the new HTTP capability and operation descriptor.

## Coverage and boundary

The deterministic guard recognizes a deliberately conservative set of common
shapes: US SSNs, AWS access-key IDs, PEM private-key headers, selected
`sk-`/`sk_` API keys, and GitHub access tokens. Email addresses are allowed by
default because a pattern alone cannot distinguish public Git metadata from a
private address. Unmatched text is not a claim that the result is clean. The
plugin scans tool-result text, not arbitrary files, user prompts, tool
arguments, headers, images, or every possible secret.

For names, addresses, prose, unfamiliar credentials, and other contextual
cases, add the model-backed [`pii`](../pii/README.md) plugin after this one, or
use it on its own.

## Optional tool selection

By default, all tools are eligible. The guard scans text in the trailing
batch of tool results and skips unknown content types and cache markers.
It can replay earlier decisions on matching historical results. Enabling
it mid-session leaves previously unexamined history unchecked.

To limit the tools, export the plugin snapshot, set its `config.tools` array
to tool names (matched case-insensitively), preserve `revision`, and apply it
through the live host:

```bash
torana plugin config get pii_guard > plugin-settings.json
torana plugin config apply pii_guard --file plugin-settings.json --yes
```

Unknown tool names still err toward scanning. Disable the guard with
`torana plugin disable pii_guard --yes`. For errors, inspect
`torana plugin status`, `torana feed`, and the log path from `torana status`.
