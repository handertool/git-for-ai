# Spec Delta

## Purpose

Provides explicit, on-demand checkpoint and history actions in the GitHub Copilot app while keeping the local Git for AI CLI as the source of truth.

## ADDED Requirements

### Requirement: Offer on-demand checkpoint and history actions
The Copilot App plugin SHALL let a user explicitly request checkpoint creation, listing, comparison, branch creation, and isolated restore through the Git for AI CLI.

#### Scenario: User requests a supported action
- **WHEN** a user requests one of the supported checkpoint or history actions in an eligible Copilot App session
- **THEN** the plugin invokes the corresponding CLI operation in the current repository and reports its actual result

### Requirement: Require local repository and CLI availability
The plugin SHALL run a local CLI action only when the current session can access the intended Git repository and an installed `git-for-ai` executable; otherwise it SHALL report the missing prerequisite and SHALL NOT claim the action succeeded.

#### Scenario: CLI or repository is unavailable
- **WHEN** the current session cannot access the intended Git repository or executable
- **THEN** the plugin reports that the action could not run and makes no checkpoint or success claim

### Requirement: Keep on-demand actions available independently from automatic capture
On-demand actions SHALL NOT depend on an iteration hook or infer a stable session ID. Automatic capture SHALL remain a separate capability gated on verified app support; an on-demand checkpoint without a stable ID SHALL use the CLI's unattributed behavior.

#### Scenario: Create without verified session identity
- **WHEN** a user requests an on-demand checkpoint and no stable session ID is available
- **THEN** the plugin creates it without `--session-id`, and history displays it as unattributed

#### Scenario: Automatic capture is unavailable
- **WHEN** automatic capture is disabled because its app completion event or stable session identity has not been verified
- **THEN** the user can still explicitly request checkpoint creation and other supported on-demand actions
