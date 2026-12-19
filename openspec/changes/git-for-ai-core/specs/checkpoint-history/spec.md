# Spec Delta

## Purpose

Git for AI preserves useful repository states during AI-assisted work and lets users inspect or resume them while keeping ordinary Git history and later iterations intact.

## ADDED Requirements

### Requirement: Checkpoint captures repository changes without altering the active Git state
The CLI SHALL save a checkpoint of tracked changes and non-ignored untracked files without changing the current branch, index, or working tree.

#### Scenario: Capture a dirty working tree
- **WHEN** a user creates a checkpoint in a Git repository with staged, unstaged, and non-ignored untracked changes
- **THEN** the checkpoint contains those changes and the active branch, index, and working tree remain unchanged

#### Scenario: Exclude ignored files
- **WHEN** a user creates a checkpoint while ignored files are present
- **THEN** ignored files are not included in the checkpoint

### Requirement: Checkpoints remain available as a separate history
The CLI SHALL retain checkpoints independently from normal branch history and SHALL NOT remove later checkpoints when a user inspects, compares, restores, or branches from an earlier checkpoint.

#### Scenario: List checkpoints
- **WHEN** a user lists checkpoints
- **THEN** the CLI groups checkpoints by originating branch and then session, showing each checkpoint's ID, time, and source in chronological order within each session

#### Scenario: Compare checkpoints
- **WHEN** a user compares two checkpoints
- **THEN** the CLI shows the repository changes between the selected states without modifying either checkpoint or the working tree

### Requirement: Associate checkpoints with their branch and AI session
The CLI SHALL record the originating branch name at checkpoint creation, or `detached HEAD` and the short commit ID if HEAD is detached, and a stable opaque AI-session identifier when provided. An automated integration SHALL provide a stable identifier; a manual checkpoint without one SHALL be shown as `unattributed`. This metadata SHALL NOT create, switch, or rewrite ordinary Git branches.

#### Scenario: Record checkpoints from multiple sessions on one branch
- **WHEN** two distinct AI sessions create checkpoints on the same branch
- **THEN** the CLI shows both distinct session histories under that branch without merging their snapshots or losing either history

#### Scenario: Record a checkpoint while detached
- **WHEN** a checkpoint is created while HEAD is detached
- **THEN** the checkpoint is labeled as detached HEAD with the short commit ID rather than an invented branch

### Requirement: Resume an earlier checkpoint non-destructively
The CLI SHALL make an earlier checkpoint available on a new Git branch or isolated worktree and SHALL preserve the current branch, working tree, and all later checkpoints.

#### Scenario: Branch from an earlier checkpoint
- **WHEN** a user branches from a selected checkpoint
- **THEN** the new branch starts at that checkpoint and the existing branch and later checkpoints remain available

#### Scenario: Restore an earlier checkpoint
- **WHEN** a user restores a selected checkpoint
- **THEN** the checkpoint is materialized in a new branch or isolated worktree rather than replacing the current working tree

### Requirement: Checkpoint data stays local and excludes conversation content
The CLI SHALL store checkpoint data in the local repository by default and SHALL NOT capture prompts, responses, or other AI conversation content.

#### Scenario: Create a local checkpoint
- **WHEN** a checkpoint is created
- **THEN** its repository data is retained locally and no remote service is contacted

#### Scenario: Capture repository state only
- **WHEN** an AI integration requests a checkpoint
- **THEN** the checkpoint contains repository state but no prompt or response text
