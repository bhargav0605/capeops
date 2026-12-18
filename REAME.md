# Superhero Mission Planner

A Go project that imports a superhero roster into PostgreSQL on Aether
and uses it to recommend teams for fictional missions. The planner will
explain which heroes cover the required roles and how well a team can
handle losing a member.

## Responsibilities

| Role | Owner | Responsibility |
|---|---|---|
| System design | Bhargav | Own the architecture, API contracts, data model, and technical decisions. Explain the reasoning and trade-offs. |
| Development | Bhargav | Write the Go code and SQL, verify behavior locally, and share changes for review. |
| DevOps and SRE | Bhargav | Own deployment and operations as the product grows, including EC2, observability, rollback, and recovery. |
| Project management | Codex | Define one task at a time, agree on acceptance criteria, and confirm when the evidence supports moving forward. |
| Design and engineering review | Codex | Challenge design decisions with concrete failure cases, review the code, and test agreed behavior locally or on the supplied EC2 test deployment. |

## How we work

1. Bhargav proposes a design and explains why he chose it.
2. Codex asks one focused design question at a time. Bhargav makes the final call.
3. We agree on what the task must demonstrate. Bhargav implements it.
4. When the change is ready, Bhargav shares the code or commit, the run command,
   and relevant output. Codex reviews it and gives direct feedback with expected
   behavior, actual behavior, and reproduction steps.
5. Once the acceptance criteria pass, Codex confirms completion and defines
   the next task.

## Check-ins and pause words

| Phrase | Effect |
|---|---|
| `STASIS` | Pause this project's check-ins until Bhargav resumes. |
| `STASIS until <date or time>` | Pause this project's check-ins until the specified time. |
| `RESUME MISSION` | Resume the project and any previously enabled check-ins. |

This project chat is the review and check-in channel. Scheduled check-ins
start when Bhargav asks to activate them. The proposed cadence is one
check-in at the agreed time and one follow-up after 48 hours if a task
is still waiting for a reply.

## First milestone

Fetch the full roster from `/all.json` and save it to PostgreSQL on Aether.
Verify a successful import, a repeated import, and a failed import.
Then run the verified importer periodically in a background job.
