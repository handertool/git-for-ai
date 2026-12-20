# Design

## Context

See `proposal.md` for motivation and `specs/` for required behavior. This is a greenfield repository with no existing code or conventions to preserve. GitHub documents plugins for the Copilot app and says plugins can include hooks, but the published hooks reference documents event contracts for Copilot CLI and cloud agent, not the app. Copilot CLI documents `agentStop` after an agent response; that does not establish that the app fires the same event.

## Goals / Non-Goals

**Goals:**
- Keep the CLI and checkpoint format independent of any one AI provider.
- Preserve exact repository snapshots without changing the active branch, index, or working tree.
- Provide explicit, on-demand Copilot app actions through a supported plugin skill.
- Retain manual checkpointing and enable conditional automatic capture only after its lifecycle event and stable session identity are verified on the Copilot app.
- Leave branching, restoring, and milestone decisions to the user.

**Non-Goals:**
- Replace Git, modify normal Git commands, or synchronize checkpoints to a remote service.
- Save prompts, responses, or conversation transcripts.
- Treat on-demand actions or filesystem quiet periods as equivalent to an automatic end-of-iteration event.

## Decisions

1. **Build a portable `git-for-ai` CLI in Go, using the installed Git executable.** Go provides a single distributable binary for the initial cross-platform CLI; delegating object and worktree operations to Git avoids reimplementing Git semantics. The CLI reports a clear error outside a Git working tree.

2. **Represent checkpoints with Git objects and private refs.** Capture the index and working-tree contents (including non-ignored untracked files) using a temporary index, then write a snapshot commit referenced under `refs/git-for-ai/checkpoints/`. This keeps objects reachable by Git garbage collection without moving normal branches or rewriting the user's index. Store only checkpoint metadata such as ID, time, source, originating branch name, and stable opaque session ID when provided; never include conversation text. Inspect, compare, and list operations read these refs. A branch operation creates a normal branch at the selected checkpoint; restore creates a separate worktree from it, leaving the active worktree untouched.

   **Alternative considered:** Stashing or committing to the active branch would modify user-visible Git state and make restoring old iterations more destructive, so neither is used.

3. **Provide on-demand Copilot app actions through an Agent Plugins 1.0 skill.** Package the skill at `skills/git-for-ai/SKILL.md`. When the user explicitly requests checkpoint creation, listing, comparison, branch creation, or isolated restore, the skill instructs the agent to invoke the existing `git-for-ai` CLI in the target local repository and report the command's actual output or error. The skill is agent-mediated, not a guaranteed tool button. Run an action only when the current app session can access the intended repository and the CLI is installed and reachable; validate this in the app, and report missing prerequisites without claiming success. Do not assume local CLI access in cloud or other non-local contexts. Do not infer a session ID from a prompt or title; omit `--session-id` unless a stable value is explicitly provided, so the CLI uses `unattributed` otherwise. These explicit actions remain available when automatic capture is gated or unavailable.

   Do not add an MCP server to this version because the Copilot App plugin's MCP process and workspace-path execution contract has not been verified. Keep the existing diagnostic hook as a separate compatibility probe, not part of the on-demand skill plugin. Automatic capture remains gated on task 1.1 verifying both an App completion event and stable session identity; do not wire or claim automatic capture before then. The current diagnostic produced no observable probe log, which is inconclusive and does not pass the gate. If verification fails, report the limitation and request a user decision before changing the integration target or proposing an approximate trigger.

4. **Use explicit safe commands.** The initial command surface is `checkpoint create`, `checkpoint list`, `checkpoint diff`, `branch`, and `restore`. `branch` creates a branch without switching the current checkout; `restore` requires a new worktree destination and never overwrites an existing path. Automatic app capture uses the same checkpoint creation path with source `automatic`; it only saves a checkpoint and never branches, restores, or marks a milestone.

5. **Present a branch-scoped history across AI sessions.** `checkpoint list` groups checkpoints by their originating branch, then by stable session ID, with each session's checkpoints in chronological order. Grouping is metadata over private checkpoint refs, not a graph view or a real Git branch per session. A manual checkpoint without a session ID appears as `unattributed`; a detached HEAD is labeled with its short commit ID.

   Preserve the branch name captured when each checkpoint is created. After a branch is renamed or deleted, keep existing checkpoints under that original name rather than guessing a new association from ancestry; new checkpoints after a rename use the new name. Git has no durable branch identity independent of its ref name, so preserving the captured name is deterministic. Alias tracking can be considered later.

6. **Suppress unchanged automatic snapshots.** After a verified completed-response event, compare the snapshot tree (tracked files and non-ignored untracked files, using the CLI's existing capture rules) with the latest checkpoint for that session across all branches, regardless of whether it was manual or automatic. If none exists for the session, compare with `HEAD`'s tree. Create one checkpoint with source `automatic` on the current branch only when the trees differ; otherwise do nothing. Compare file content, not branch/session metadata, so a branch-only change with identical content is a no-op, including after a branch rename. A dirty tree that differs from `HEAD` may be captured after the first completed response even if those edits predate the session. This avoids duplicate checkpoints without requiring an unverified pre-response hook or keeping a second snapshot store.

## Risks / Trade-offs

- **Copilot app hooks may not expose an end-of-iteration event or stable session identity:** keep app support unclaimed until a runtime compatibility check passes; stop and request a target decision if it fails.
- **The diagnostic may not run or may produce inconclusive evidence:** keep automatic capture disabled unless both event timing and stable identity are directly verified; absence of a log is not proof of support.
- **A first automatic checkpoint may include pre-existing dirty changes:** compare with `HEAD` when the session has no checkpoint on any branch, document this baseline, and let the user decide later how to branch from or restore the saved state.
- **The app session may not have access to the local repository or installed CLI:** validate the execution context and report the missing prerequisite; do not assume cloud or non-local sessions can run local commands.
- **A skill is agent-mediated rather than a guaranteed tool button:** describe the supported natural-language actions and report the CLI's actual result rather than implying a direct UI control.
- **Snapshots can preserve sensitive files that are not Git-ignored:** exclude ignored files, keep data local, disclose what is captured, and avoid transcript collection.
- **Hook execution can delay the agent response:** keep capture local and bounded; surface failures rather than report a checkpoint that was not saved.
- **Additional Git refs may appear in low-level ref listings:** namespace all refs under `refs/git-for-ai/` and leave ordinary refs unchanged.

## Migration Plan

No existing data or code needs migration. Installing and enabling the skill plugin provides explicit on-demand actions, subject to local repository and CLI availability; manual checkpointing remains available while automatic capture is gated. After task 1.1 verifies the App completion event and stable session identity, automatic capture can be enabled for changed repository trees only. Disabling or uninstalling the plugin stops future skill-mediated actions, while the CLI and existing checkpoint refs remain available. The integration never chooses branches, restores, or milestones for the user.

## References

- [Copilot app customization](https://docs.github.com/en/copilot/how-tos/github-copilot-app/customize-github-copilot-app)
- [Plugins for GitHub Copilot](https://docs.github.com/en/copilot/concepts/customizations/plugins)
- [Agent skills](https://docs.github.com/en/copilot/concepts/customizations/agent-skills)
- [Hooks reference](https://docs.github.com/en/copilot/reference/hooks-reference)
- [Using hooks with Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/use-hooks)
