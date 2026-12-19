# Tasks

## 1. Verify Copilot App Lifecycle Support

- [ ] 1.1 Build a minimal diagnostic plugin hook and verify in the GitHub Copilot app that it fires once after a completed response, does not fire for intermediate tool calls, can invoke a local command in the repository, and stays within the hook timeout. Verify that the event provides a stable session identifier across iterations and distinct identifiers for two sessions on the same branch. Record only event counts and identity-availability/stability outcomes, never identifier values, prompts, responses, or tool payloads. If the event or stable identity cannot be verified, stop app integration work and report the limitation and documented alternatives for user selection.

## 2. Implement the Git-Backed CLI

- [x] 2.1 Create the Go module and `git-for-ai` command structure; verify it builds, displays command help, and reports a clear error when run outside a Git working tree.
- [x] 2.2 Implement checkpoint creation with private Git refs and a temporary index; verify tests cover staged, unstaged, and non-ignored untracked changes, ignored-file exclusion, and unchanged branch/index/working-tree state.
- [x] 2.3 Implement checkpoint listing, comparison, branch creation, and restore into a new worktree; verify tests prove earlier checkpoints remain usable and current work is not overwritten, and document the CLI commands and local storage behavior.
- [x] 2.4 Record the originating branch and stable session identifier in checkpoint metadata; add `--session-id` to `checkpoint create`; verify checkpoints without an identifier appear as `unattributed` and detached HEAD is labeled with its short commit ID.
- [x] 2.5 Group `checkpoint list` by originating branch and then session, preserving chronological order within each session; test that two sessions on one branch remain distinct and visible together.
- [x] 2.6 Preserve each checkpoint's recorded branch name after a later branch rename or deletion; test that history is not reassigned by inferring ancestry and that new checkpoints use the renamed branch name.

## 3. Package the Copilot App Plugin

- [ ] 3.1 Package an Agent Plugins 1.0 Copilot App plugin with a `skills/git-for-ai/SKILL.md` for explicit, on-demand `checkpoint create`, `checkpoint list`, `checkpoint diff`, `branch`, and `restore` actions, and add it to the marketplace. Verify in an App session with a local repository that the skill invokes the installed CLI only on user request, reports actual command results and errors, and reports missing repository or CLI access without claiming success. Do not trigger automatic capture or invent session IDs; omit `--session-id` when no stable value is verified or explicitly provided. This task does not depend on task 1.1.
- [x] 3.2 Document plugin installation, enablement, disablement, and uninstall; marketplace publication and repository read-access prerequisites; CLI installation and availability; on-demand usage and troubleshooting; local versus non-local execution limits; branch/session history and unattributed checkpoints; and metadata privacy. Verify the plugin manifest and skill format, and smoke-test installation and actions in the Copilot app when a hosted marketplace is available.
- [ ] 3.3 After task 1.1 passes, implement automatic capture using the verified Copilot app completion event and stable session identifier; verify one checkpoint per completed iteration, none for intermediate tool events, and distinct session histories grouped under the same branch without storing conversation content. Do not substitute another trigger or host if task 1.1 fails.
