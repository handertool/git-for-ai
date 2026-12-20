# Git for AI

Git for AI is a local CLI for saving and revisiting repository states during AI-assisted work. It complements Git and does not change the active branch or working tree when creating a checkpoint.

## Build and test

```sh
go test ./...
go build -o git-for-ai .
```

Git must be installed and the command must run inside a Git working tree.

## Commands

```sh
git-for-ai checkpoint create [--source manual] [--session-id <id>] [--if-changed]
git-for-ai checkpoint list
git-for-ai checkpoint diff <first-checkpoint-id> <second-checkpoint-id>
git-for-ai branch <checkpoint-id> <branch-name>
git-for-ai restore <checkpoint-id> <new-worktree-path>
```

`checkpoint create` snapshots tracked files and non-ignored untracked files. Git's normal ignore behavior applies: ignored untracked files are excluded, while files already tracked remain part of the snapshot. Staged and unstaged changes are captured as file contents; their staging distinction is not preserved. The optional source label defaults to `manual` and accepts 1 to 64 letters, numbers, dots, underscores, or hyphens.

`--if-changed` is an optional helper for integrations: it compares the snapshot tree with the latest checkpoint for the session across branches, regardless of source, or with `HEAD` when the session has no checkpoint. If the trees match, it prints `Repository unchanged; no checkpoint created.` and creates no ref. Without this flag, `checkpoint create` always creates a checkpoint, even when the file content matches an earlier state.

`--session-id` is an optional stable, opaque identifier for the AI session. If omitted, the checkpoint appears under `unattributed`. The checkpoint records the branch name at creation; detached HEAD checkpoints show the short commit ID. `checkpoint list` groups rows by originating branch and session, then orders each session's checkpoints chronologically. Renaming or deleting a branch does not relabel existing checkpoints; new checkpoints use the current branch name.

`branch` creates a branch at the selected checkpoint without checking it out. `restore` creates a detached worktree at the provided path; the path must not already exist. Relative worktree paths are resolved from the repository root.

## Storage and privacy

Checkpoints are Git commits referenced under `refs/git-for-ai/checkpoints/`. Creating one writes local Git objects and a private ref; it does not contact a remote or move normal branch refs. Checkpoints contain repository files and metadata (source, originating branch, and optional session ID), not AI prompts or responses. They are not encrypted, so use `.gitignore` for sensitive untracked files. If you create a branch from a checkpoint and later push that branch, normal Git behavior can publish its checkpoint commit and metadata.

## Copilot app plugin

The installable Agent Plugins 1.0 package is in `plugins/git-for-ai/`. It provides the `git-for-ai` skill for explicit, on-demand checkpoint creation, history listing, comparison, branch creation, and isolated restore. The skill is agent-mediated, not a guaranteed tool button. It runs only when requested and does not install a lifecycle hook or create checkpoints automatically.

The Copilot App session must be able to access the intended local Git repository and an installed `git-for-ai` executable on its `PATH`. Build the CLI from this repository with `go build -o git-for-ai .` (use `go build -o git-for-ai.exe .` on Windows), then install or copy the binary to a directory on `PATH`. If the App session cannot access the repository or executable, the skill must report that prerequisite rather than claim success. Do not assume a cloud or other non-local session can execute a local CLI.

### Install and manage

To distribute the plugin, host the marketplace in a Git repository accessible to the intended users and ensure they have read access. Add that repository in the Copilot App under **Customize** using the marketplace settings control. Then browse for `git-for-ai` and install it. To enable or disable it, open **Customize > Installed** and use its toggle. The App documentation describes enablement and disablement but does not specify a separate uninstall flow; if the App offers a remove action, removing the plugin does not uninstall the CLI or delete checkpoint refs.

### Use and troubleshoot

Ask the Copilot App to create or inspect checkpoints in the current repository. The skill invokes the existing CLI commands shown above and reports their actual output or error. For diff, branch, or restore, provide the required checkpoint IDs, branch name, or new worktree path. A restore destination must not already exist. Check that the session is using the intended local repository and that `git-for-ai` is available on `PATH` if the skill reports a missing prerequisite. The existing branch/session history groups checkpoints by their recorded branch and session; when no stable session ID is explicitly provided, a checkpoint appears as `unattributed`.

The published plugin does not invent a session ID or store prompts or responses. Its checkpoint actions are on-demand; automatic capture is not active. The intended hybrid policy retains manual checkpointing and, after App support is verified and implemented, creates an automatic checkpoint only after a completed response when repository file content changed. The `--if-changed` option supports that future integration but does not enable a hook. A missing diagnostic probe record is inconclusive, so automatic capture stays disabled until both the App completion event and stable session identity are verified. The published hooks reference documents hook events for Copilot CLI and Copilot in the cloud, not the Copilot App; Copilot CLI's `agentStop` event is not evidence of App support.

For no-op suppression, automatic capture compares tracked and non-ignored untracked file content with the latest checkpoint for that session across branches, regardless of source. If the session has no checkpoint, it compares with `HEAD`; therefore a dirty tree that differs from `HEAD` may be captured after the first completed response, even if those edits predate the session. A branch-only change with identical file content does not create a checkpoint, including after a branch rename. Automatic capture only saves snapshots; the user chooses what to branch from, restore, or treat as a milestone. Manual checkpointing remains available while automatic capture is gated.
