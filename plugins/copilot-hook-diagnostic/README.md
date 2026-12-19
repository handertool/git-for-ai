# Copilot App Hook Diagnostic

This plugin is a compatibility probe, not the Git for AI integration. Its `agentStop` hook writes one literal `agentStop` line per invocation to a file in Git's metadata directory. It does not read or store the hook's JSON input, prompts, responses, or tool payloads.

The event is documented for Copilot CLI, but the Copilot app's event contract is not documented. Install this plugin in the **GitHub Copilot app**, not Copilot CLI, to test whether the app runs this event after each completed response.

## Test

1. Make this repository available to the Copilot app as a plugin marketplace and install `git-for-ai-hook-diagnostic`. The marketplace manifest is at `.github/plugin/marketplace.json`; the plugin is at `plugins/copilot-hook-diagnostic/`.
2. In a Copilot app session opened on this Git repository, send a prompt that causes an intermediate tool call and wait for the full response.
3. Check the probe file path with `git rev-parse --git-path git-for-ai-hook-probe.log`. Each line in that file represents one hook invocation. Confirm that no line is added during tool use and exactly one line is added after the response.
4. Repeat with a second response and confirm the count increases by one. Do not use the Copilot CLI to infer app behavior.

The Copilot app's marketplace setup accepts a Git repository or Git URL. This checkout currently has no Git remote, so it must be made available through an app-supported source before the test can run. If the hook is not installed or does not fire, record that result; do not treat it as successful app support.
