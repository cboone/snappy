# README Cleanup Review

The README change took the full review order. The reviewed diff exceeded 100
changed lines. The merge base was `7b0f7123791e8d9e76805a55a225ab3b81595146`.

## Anti-Patterns and Cleanup

One Nit round covered the anti-patterns review and all four cleanup aspects.

| Finding | Reviewer | Severity | Resolution |
| --- | --- | --- | --- |
| Opening the TUI can thin snapshots on first refresh | important | Important | Documented the default and offered `snappy list` for inspection. |
| A stopped service still suppresses automatic snapshots in the TUI | important | Important | Corrected the service coexistence explanation. |
| Shell installer can put Snappy outside the command search path | nit | Nit | Added a first-use command and PATH guidance. |
| Quick Start sends readers elsewhere for the service-install command | suggestion (two aspects) | Nit | Gave the command directly and linked to service controls. |
| Quick Start reads as if service users must open the TUI first | suggestion | Nit | Presented separate commands for each first use. |
| Disk Utility inspection interrupts file recovery instructions | suggestion | Nit | Moved it to the command reference. |

All findings were taken. Ended: fixes changed no behavior. The scope
recapture found no lasting changes from reviewers.

## Code and Documentation

One Nit round ran the code and documentation aspects. Error handling, tests,
and types were outside the changed prose.

| Finding | Reviewer | Severity | Resolution |
| --- | --- | --- | --- |
| TUI coexistence implies manual thinning is available | important | Important | Limited the description to creating and listing snapshots. |
| Thinning target reads as a guaranteed gap | suggestion | Nit | Described it as the spacing target. |
| Optional Time Machine backup destination disappeared | suggestion | Nit | Restored the prerequisite clarification. |

All findings were taken. Ended: fixes changed no behavior. The scope
recapture found no lasting changes from reviewers.

## Trimming and Validation

The prose trim applied eight edits. The opening rewrite was declined to
preserve the explicit audience. The comment trim had no eligible source
comments.

The README documents existing behavior. No new boundary test or planted
defect was needed. Validation uses `make lint-all`, `make vet`,
`make format-check`, and `make test-all test-scrut-install`.
