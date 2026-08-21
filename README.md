# Go Real-Time Lab

A hands-on Go learning path built around a small video-conferencing room
management service. Each sprint adds a real product capability rather than
covering an isolated programming topic.

## How We Learn

1. Start with a small product requirement.
2. Define the expected behavior and write or review the tests first.
3. You implement the solution; I provide a review, questions, and hints when
   requested.
4. After completing the task, we capture one or two Go idioms and move on to
   the next step.

There is no need to learn everything upfront. The goal is to build a working
service and be able to explain the technical decisions behind it.

## Interactive Learning Notes

- [Sprint 1: Room Registry](learning/sprint-1-foundations.html)
- [Sprint 2: HTTP API](learning/sprint-2-http-api.html)
- [Sprint 3: Concurrency](learning/sprint-3-concurrency.html)
- [Sprint 3: Context](learning/sprint-3-context.html)

## Roadmap

| Sprint | Product outcome                     | New topics                                                            |
| ------ | ----------------------------------- | --------------------------------------------------------------------- |
| 1      | In-memory room registry             | Packages, maps, constructors, typed errors, unit tests                |
| 2      | REST API for rooms and participants | `net/http`, JSON, request validation, status codes                    |
| 3      | Safe concurrent request handling    | Goroutines, mutexes, race detector, `context`                         |
| 4      | Room events and notifications       | Channels, fan-out, cancellation, backpressure                         |
| 5      | Data persistence                    | PostgreSQL, migrations, `database/sql`, transactions                  |
| 6      | Production-ready service            | Configuration, structured logging, metrics, Docker, graceful shutdown |
| 7      | Integration mini-project            | REST/gRPC, Redis or NATS, tracing, load testing                       |

## Completed: Sprint 1

`RoomRegistry` is implemented in `internal/rooms/room.go` and covered by unit
tests.

## Completed: Sprint 2

The room registry is available through an HTTP API built with `net/http` and
`encoding/json`. It supports creating rooms, retrieving rooms, and adding
participants.

## Completed: Sprint 3

`RoomRegistry` is safe under concurrent access, HTTP request contexts are
propagated to room operations, and cancellation is covered by tests.

### Completed Work

- Shared room state is protected with `sync.RWMutex`.
- Lock scope covers complete registry operations and snapshots remain isolated.
- HTTP handlers pass `r.Context()` to room operations.
- Cancellation and expired deadlines do not mutate registry state.
- Concurrent creation, lookup, and participant updates pass the race detector.

## Next: Sprint 4

Publish room lifecycle events and deliver them to subscribers while handling
fan-out, cancellation, slow consumers, and backpressure.

### API Contract

| Method and path                 | Request body                            | Successful response                 |
| ------------------------------- | --------------------------------------- | ----------------------------------- |
| `POST /rooms`                   | `{"id":"daily-sync","owner_id":"alex"}` | `201 Created` with the room JSON    |
| `GET /rooms/{id}`               | —                                       | `200 OK` with the room JSON         |
| `POST /rooms/{id}/participants` | `{"participant_id":"maria"}`            | `200 OK` with the updated room JSON |

Room JSON:

```json
{
  "id": "daily-sync",
  "owner_id": "alex",
  "participants": ["alex", "maria"]
}
```

### Definition of Done

- Existing HTTP behavior and status codes remain unchanged.
- Concurrent access does not corrupt rooms or participant lists.
- Callers cannot mutate registry state without using registry methods.
- Request cancellation is available to operations that need it.
- All tests pass with the race detector enabled.

Run the tests with:

```bash
go test -race ./...
```
