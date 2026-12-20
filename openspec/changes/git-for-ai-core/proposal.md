# Proposal

## Why

AI coding sessions produce useful intermediate repository states that ordinary Git history does not preserve automatically. Git for AI adds opt-in, non-destructive checkpoints around AI work while keeping Git as the source of truth for branches and collaboration.

## What Changes

- Add a Git-complementary CLI for creating and browsing checkpoints, comparing iterations, and restoring or branching from an earlier state without deleting later checkpoints.
- Add an installable GitHub Copilot app plugin for explicit, on-demand checkpoint and history actions. The plugin invokes the existing local `git-for-ai` CLI for checkpoint creation, listing, comparison, branch creation, and isolated restore; it does not require an iteration hook.
- Retain manual checkpointing and add automatic Copilot app checkpoints after completed responses only when the repository file state changed. Keep automatic capture gated on verification of both an App completion event and stable session identity.
- Make automatic capture save snapshots only; the user explicitly chooses which checkpoint to branch from, restore, or treat as a milestone.
- Keep checkpoints local to the repository by default and avoid recording prompts or other conversation content.

## Capabilities

### New Capabilities
- `checkpoint-history`: Git-native, branch-scoped checkpoint history grouped by AI session, with listing, comparison, restore, and branching while preserving later checkpoints.
- `copilot-on-demand-actions`: An installable Copilot App skill for user-requested checkpoint and history operations through the existing CLI.
- `copilot-iteration-capture`: Conditional automatic checkpoints after completed Copilot app responses, suppressed when repository file content is unchanged, and gated on verifying a stable session identity as well as an iteration-completion event.

### Modified Capabilities

None.

## Impact

This is a greenfield CLI and plugin project. It will add local Git metadata/storage and an installable GitHub Copilot app plugin with explicit, skill-mediated actions through the existing `git-for-ai` CLI. Invocation is agent-mediated, not a guaranteed tool button, and requires a local repository session where the CLI is installed and accessible. The App execution context and plugin installation path must be validated; if the repository or CLI is unavailable, the plugin reports the missing prerequisite and does not claim success or fall back to another trigger. Automatic capture remains gated until both an App completion event and stable session identity are verified. Once enabled, it compares repository file content at completed responses with the latest checkpoint for that session across branches, or with `HEAD` when the session has no checkpoint, and creates a checkpoint only when content differs. The comparison covers tracked files and non-ignored untracked files; unchanged content creates no checkpoint, even when only branch metadata changed. A dirty tree differing from `HEAD` may therefore be captured at the first completed response, even if those edits predate the session. Automatic capture does not branch, restore, or designate milestones; those choices remain with the user. GitHub documents plugin and skill support in the Copilot app, while its hooks reference defines events for Copilot CLI and Copilot in the cloud, not the app. Branch/session identifiers are local checkpoint metadata only; this does not create per-session Git branches or capture conversation content.

References: [Copilot app customization](https://docs.github.com/en/copilot/how-tos/github-copilot-app/customize-github-copilot-app), [plugins for GitHub Copilot](https://docs.github.com/en/copilot/concepts/customizations/plugins), [hooks reference](https://docs.github.com/en/copilot/reference/hooks-reference), and [using hooks with Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/use-hooks).
