# todo-api


This is a REST API for to-do list written in Go, using the chi router and in-memory storage (for now)

For now it can:
- Create
- Edit
- Delete
- Read

To run project:
`go run ./cmd/api`

To run test:
`go test ./...`

Endpoint Table:
| Method | Path        | Description                             | Status codes       |
| ---    | ---         | ---                                     | ---                |
| POST   | /tasks      | Create new task. Max title length - 100 | 201, 400, 500      |
| GET    | /tasks/{id} | Read task by ID                         | 200, 400, 404      |
| GET    | /tasks      | Read all tasks                          | 200, 500           |
| DELETE | /tasks/{id} | Delete tasks by ID                      | 204, 400, 404, 500 |
| PATCH  | /tasks/{id} | Edit task by id. Max title length - 100 | 200, 400, 404, 500 |

Errors type:
`{"error": "..."}`
