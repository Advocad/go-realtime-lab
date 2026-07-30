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

## Roadmap

| Sprint | Product outcome                     | New topics                                                            |
| ------ | ----------------------------------- | --------------------------------------------------------------------- |
| 1      | In-memory room registry             | Packages, maps, constructors, typed errors, unit tests                |
| 2      | REST API for rooms and participants | `net/http`, JSON, request validation, status codes                    |
| 3      | Safe concurrent request handling    | Goroutines, mutexes, race detector, `context`                         |
| 4      | Room events and notifications       | Channels, fan-out, cancellation, backpressure                        |
| 5      | Data persistence                    | PostgreSQL, migrations, `database/sql`, transactions                  |
| 6      | Production-ready service            | Configuration, structured logging, metrics, Docker, graceful shutdown |
| 7      | Integration mini-project            | REST/gRPC, Redis or NATS, tracing, load testing                       |

## Completed: Sprint 1

`RoomRegistry` is implemented in `internal/rooms/room.go` and covered by unit
tests.

## Current: Sprint 2

Add an HTTP API on top of `RoomRegistry` using `net/http` and `encoding/json`.

### API Contract

| Method and path                 | Request body                             | Successful response                      |
| ------------------------------- | ---------------------------------------- | ---------------------------------------- |
| `POST /rooms`                   | `{"id":"daily-sync","owner_id":"alex"}` | `201 Created` with the room JSON          |
| `GET /rooms/{id}`               | —                                        | `200 OK` with the room JSON               |
| `POST /rooms/{id}/participants` | `{"participant_id":"maria"}`          | `200 OK` with the updated room JSON       |

Room JSON:

```json
{
  "id": "daily-sync",
  "owner_id": "alex",
  "participants": ["alex", "maria"]
}
```

### HTTP Layer Rules

- Malformed JSON returns `400 Bad Request`.
- Validation errors, duplicates, and full rooms return `400 Bad Request`.
- A room that does not exist returns `404 Not Found`.
- Unknown routes return `404 Not Found`.
- Unsupported methods return `405 Method Not Allowed`.
- Create the `internal/httpapi` package.
- Start with a test and handler for `POST /rooms`.

Run the tests with:

```bash
go test ./...
```
