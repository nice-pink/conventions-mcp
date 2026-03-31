# Stack Conventions

Always use the project-standard dependencies. Do not introduce alternatives:

| Role | Dependency |
|------|-----------|
| HTTP server | `github.com/gin-gonic/gin` |
| Database | `github.com/jackc/pgx/v5` |

Before applying these defaults, check `go.mod` and existing imports. If the codebase already uses a different library for one of these roles, keep it — do not swap it out. Only flag or enforce the defaults when no choice has already been made.
