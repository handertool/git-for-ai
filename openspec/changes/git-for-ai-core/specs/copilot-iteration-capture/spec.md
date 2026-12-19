# Spec Delta

## Purpose

This capability connects Git for AI to supported Copilot lifecycle events so completed AI iterations can be checkpointed automatically without storing conversation content.

## ADDED Requirements

### Requirement: Capture completed Copilot iterations automatically
The Copilot integration SHALL create one repository checkpoint after each completed iteration using an event verified to fire at that boundary on the supported Copilot app surface. Each checkpoint SHALL include the originating branch and a stable opaque session identifier.

#### Scenario: A completed iteration fires the verified event
- **WHEN** a Copilot app iteration completes and its verified completion event fires in a Git repository
- **THEN** the integration requests a repository-state checkpoint with the originating branch and stable session identifier without requiring a manual checkpoint command

#### Scenario: An intermediate tool event occurs
- **WHEN** Copilot invokes a tool but the iteration has not completed
- **THEN** the integration does not create an iteration checkpoint for that tool event

#### Scenario: Multiple sessions checkpoint the same branch
- **WHEN** two Copilot app sessions complete iterations on the same branch
- **THEN** each checkpoint carries that branch and its session's distinct stable identifier, and both session histories appear under one branch group

### Requirement: Do not claim unsupported automatic app integration
The integration SHALL report when the Copilot app surface does not provide either a verified per-iteration event or a stable session identifier and SHALL NOT silently replace automatic capture with manual capture or an approximate trigger. A compatibility diagnostic SHALL record only event counts and identity availability/stability outcomes; it SHALL NOT persist session identifier values, prompts, responses, or tool payloads.

#### Scenario: Completion event or stable session identity is unavailable
- **WHEN** the installed Copilot app cannot provide a verified per-iteration event or stable session identifier to the plugin
- **THEN** automatic app capture remains disabled, the limitation is reported, and documented alternatives are presented for user selection

### Requirement: Keep Copilot conversation content out of checkpoints
The Copilot integration SHALL pass only the repository context and branch/session metadata needed to create a checkpoint and SHALL NOT persist prompts, responses, or conversation transcripts.

#### Scenario: Checkpoint follows an AI iteration
- **WHEN** the integration creates a checkpoint after a completed iteration
- **THEN** the saved data contains repository state and branch/session metadata only and excludes prompt and response content
