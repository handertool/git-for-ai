---
name: git-for-ai
description: Use when the user explicitly asks to create or inspect Git for AI checkpoints in the current local repository.
---

# Git for AI checkpoint actions

Run these actions only when the user explicitly requests one. Never create checkpoints automatically after edits, tool use, or a response.

Automatic Copilot App capture is not active in this plugin. Do not imply that a checkpoint is created after a response. The CLI's `--if-changed` option is only a helper for a separately verified integration; do not add it to an explicit checkpoint request unless the user asks for conditional capture.

## Check prerequisites

Use the Copilot App's repository command execution in the intended repository. Confirm the working directory is inside the intended Git repository with `git rev-parse --show-toplevel`, and confirm `git-for-ai` is installed and reachable from that environment. If the session is cloud-based, non-local, or cannot execute local repository commands, do not assume it can access the user's local repository or CLI. Report the missing prerequisite and do not claim the action succeeded.

## Run the requested action

Invoke the CLI in the intended repository and report its actual output or error. Do not claim success unless the command exits successfully. If a required checkpoint ID, branch name, or restore destination is missing, ask the user rather than choosing one.

- Create a checkpoint with `git-for-ai checkpoint create`. Pass `--source <label>` only when the user requests a source label. Do not infer or invent a session ID. Pass `--session-id <id>` only when the user explicitly provides a stable opaque ID; otherwise omit it so the checkpoint is listed as `unattributed`.
- List history with `git-for-ai checkpoint list`.
- Compare two checkpoints with `git-for-ai checkpoint diff <first-checkpoint-id> <second-checkpoint-id>`.
- Create a branch with `git-for-ai branch <checkpoint-id> <branch-name>`. This creates the branch without checking it out.
- Restore a checkpoint with `git-for-ai restore <checkpoint-id> <new-worktree-path>`. The destination must not already exist; restore creates a detached worktree and leaves the current worktree unchanged.

Pass user-provided arguments as command arguments using the available process interface or quote them correctly for the active shell. Do not construct an unquoted shell command from user input.

Checkpoint creation stores repository files and metadata locally, not prompts or responses. Git's normal ignore behavior excludes ignored untracked files; tracked files are still included.
