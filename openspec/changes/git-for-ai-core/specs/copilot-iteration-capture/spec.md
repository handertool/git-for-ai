# Spec Delta

## Purpose

This capability connects Git for AI to supported Copilot lifecycle events so completed AI iterations can be checkpointed automatically without storing conversation content.

## ADDED Requirements

### Requirement: Capture changed repository state after completed Copilot responses
The Copilot integration SHALL create an automatic checkpoint after a completed response only when the repository snapshot tree differs from its comparison baseline. Each checkpoint SHALL include the originating branch and a stable opaque session identifier.

#### Scenario: A completed response changes repository content
- **WHEN** a verified completion event fires and the snapshot tree differs from the latest checkpoint for that session across branches, or from `HEAD` when that session has no checkpoint
- **THEN** the integration creates one checkpoint with source `automatic`, the originating branch, and the stable session identifier

#### Scenario: A completed response leaves repository content unchanged
- **WHEN** a verified completion event fires and the snapshot tree matches its comparison baseline
- **THEN** the integration creates no checkpoint, even if the branch metadata changed

#### Scenario: No checkpoint exists for the session
- **WHEN** a verified completion event fires and the session has no checkpoint on any branch
- **THEN** the integration compares the snapshot tree with `HEAD`; a dirty tree that differs from `HEAD` may be captured even if those changes predate the session

#### Scenario: An intermediate tool event occurs
- **WHEN** Copilot invokes a tool but the iteration has not completed
- **THEN** the integration does not create an iteration checkpoint for that tool event

### Requirement: Automatic capture does not choose how checkpoints are used
Automatic capture SHALL save repository snapshots only; branching, restoring, and designating a checkpoint as a milestone SHALL remain explicit user decisions.

#### Scenario: A checkpoint is captured automatically
- **WHEN** the integration creates an automatic checkpoint after a completed response
- **THEN** it does not create or switch branches, restore a worktree, or designate the checkpoint as a milestone

### Requirement: Do not claim unsupported automatic app integration
The integration SHALL report when the Copilot app surface does not provide either a verified per-iteration event or a stable session identifier and SHALL NOT silently replace automatic capture with manual capture or an approximate trigger. A compatibility diagnostic SHALL record only event counts and identity availability/stability outcomes; it SHALL NOT persist session identifier values, prompts, responses, or tool payloads.

#### Scenario: Completion event or stable session identity is unavailable
- **WHEN** the installed Copilot app cannot provide a verified per-iteration event or stable session identifier to the plugin
- **THEN** automatic app capture remains disabled, the limitation is reported, and documented alternatives are presented for user selection

#### Scenario: Diagnostic result is inconclusive
- **WHEN** the compatibility diagnostic produces no observable event record or otherwise cannot establish event and identity behavior
- **THEN** automatic app capture remains disabled and the diagnostic is not treated as proof that the hook is supported

### Requirement: Keep Copilot conversation content out of checkpoints
The Copilot integration SHALL pass only the repository context and branch/session metadata needed to create a checkpoint and SHALL NOT persist prompts, responses, or conversation transcripts.

#### Scenario: Checkpoint follows an AI iteration
- **WHEN** the integration creates a checkpoint after a completed iteration
- **THEN** the saved data contains repository state and branch/session metadata only and excludes prompt and response content
