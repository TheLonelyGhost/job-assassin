# Application Lifecycle

Job Assassin tracks each job application through a fixed sequence of phases. Every application moves forward one phase at a time, and ends in either an **accepted** or **rejected** terminal state.

## Phases

| Phase | Description |
|-------|-------------|
| `spotted` | You found the listing but have not yet applied |
| `applied` | You submitted your application |
| `screening` | An initial screening is underway (phone screen, recruiter call, etc.) |
| `interview` | You are in the interview stage |
| `offer` | You have received an offer |

Terminal outcomes (set separately, not part of the advance sequence):

| Outcome | Description |
|---------|-------------|
| `accepted` | You accepted the offer |
| `rejected` | The application ended without an offer, or you declined |

## Advancing Phases

Use `POST /applications/{id}/advance` to move an application to the next phase. Phases advance in order: `spotted` → `applied` → `screening` → `interview` → `offer`.

Attempting to advance past `offer`, or advancing a terminal application, returns HTTP `409 Conflict`.

## Accepting an Offer

Once an application is in the `offer` phase, call `POST /applications/{id}/accept` to mark it accepted. Only applications that have reached the `offer` phase can be accepted.

## Rejecting an Application

Call `POST /applications/{id}/reject` to mark an application as rejected. An application must have at least been `applied` before it can be rejected. Rejecting a terminal application returns HTTP `409 Conflict`.

## Rules

- Phases are strictly ordered; you cannot skip phases.
- Once an application is terminal (accepted or rejected), no further transitions are allowed.
- Timestamps are recorded automatically at each transition (UTC).
