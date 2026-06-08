# Spec: User Documentation

## Purpose

Defines requirements for end-user documentation, including the project README and per-capability documentation files under `docs/`.

## Requirements

### Requirement: Project README exists
The project SHALL have a `README.md` at the repository root.

#### Scenario: README is present
- **WHEN** a user visits the repository root
- **THEN** a `README.md` file SHALL be present

### Requirement: README covers essential sections
`README.md` SHALL contain sections for: what the project does, prerequisites, installation, quick-start usage, and links to detailed documentation.

#### Scenario: README contains required sections
- **WHEN** `README.md` is read
- **THEN** it SHALL include a project description, installation instructions, a quick-start example, and at least one link to a file under `docs/`

### Requirement: Detailed docs directory exists
The project SHALL have a `docs/` directory containing at least one Markdown file with detailed usage documentation.

#### Scenario: docs directory is present
- **WHEN** a user navigates to `docs/`
- **THEN** at least one `.md` file SHALL be present

### Requirement: Per-capability documentation files
Each user-facing capability SHALL have a corresponding documentation file at `docs/<capability-name>.md` using the same kebab-case identifier as the capability spec.

#### Scenario: Capability doc file exists
- **WHEN** a capability is listed in `openspec/specs/`
- **THEN** a corresponding file at `docs/<capability-name>.md` SHOULD exist

#### Scenario: Doc filename matches spec name
- **WHEN** a doc file is created for a capability
- **THEN** its filename (without extension) SHALL match the kebab-case name of the corresponding spec directory

### Requirement: Documentation stays current with code changes
Any code change that alters user-facing behavior SHALL include corresponding updates to `README.md` or the relevant `docs/*.md` file(s) in the same changeset.

#### Scenario: Behavioral change includes doc update
- **WHEN** a pull request modifies user-facing behavior
- **THEN** the diff SHALL include updates to the relevant documentation file(s)
