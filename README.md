# TaskFlow

A minimal but production-shaped task management app: users register, log in, create projects, add tasks, and assign them to teammates. Built as a take-home for a full-stack role.

---

## 1. Overview

**What it does**
- User registration and JWT-based login (24h tokens, bcrypt cost 12).
- Projects that belong to an owner; tasks scoped to projects.
- Tasks with status, priority, assignee, and due date.
- Kanban board with drag-and-drop status changes.
- Project owners can delete projects and any task; task creators can delete their own tasks.

**Stack**
- **Backend**: Go 1.22, [chi](https://github.com/go-chi/chi) router, [sqlx](https://github.com/jmoiron/sqlx) over PostgreSQL 16, [golang-migrate](https://github.com/golang-migrate/migrate) for schema, [slog](https://pkg.go.dev/log/slog) for structured logs, [golang-jwt](https://github.com/golang-jwt/jwt) for tokens.
- **Frontend**: React 19 + TypeScript, Vite, Tailwind CSS v4, Radix UI primitives, TanStack Query for server state, React Router v7, dnd-kit for drag-and-drop.
- **Infra**: Docker Compose with multi-stage Dockerfiles, PostgreSQL 16, auto-migrations on container start.

---

## 2. Architecture Decisions

**Monorepo, two Dockerfiles.** `backend/` and `frontend/` are independent builds wired together by the root `docker-compose.yml`. Keeps each image lean and the build graph obvious.

**chi over stdlib router.** Chi gives route grouping, middleware composition, and URL params without pulling in a framework. Stdlib would mean more routing boilerplate for no real gain at this scale.

**sqlx, not an ORM.** The data model is small (3 tables) and the queries are simple. An ORM would hide behavior we care about (joins for stats, partial updates) for convenience we don't need. Migrations are hand-written SQL for the same reason.

**Separate `store` / `handler` layers.** Handlers parse HTTP, validate, and write responses. The store owns SQL. This makes handlers readable and the store trivially swappable if we ever test it in isolation.

**JWT, not sessions.** Stateless auth keeps the backend free of session storage. Claims include `user_id` and `email`; tokens expire in 24h.

**TanStack Query for server state.** React state stays small — TanStack handles caching, refetching, and optimistic updates. Status-drag uses an optimistic mutation that rolls back on error.

**Tailwind v4 + Radix primitives** instead of a full component library. Smaller surface area, no theme lock-in, and Radix gives accessible behavior (focus trapping, keyboard handling) without dictating style.

**What I intentionally left out**
- **Project membership table.** The spec says projects are listed for owners *or anyone with tasks in them* — I implemented that without a formal `project_members` table. A dedicated membership table would be the right move for a real product (invites, roles), but it's over-scoped here.
- **Refresh tokens.** 24h JWT is enough for a take-home.
- **Rate limiting.** Belongs in a gateway, not the app.
- **WebSocket/SSE** for live updates. Pragmatically, TanStack Query's refetch on focus covers 90% of it.
- **Tests.** See §7.

**Trade-offs I accepted**
- `ListProjectsForUser` uses a `UNION` of owned projects and projects-with-my-tasks. Cleaner than a single complex query at this size; fine for the row counts involved.
- Optimistic UI only for status drag. Edits go through the modal with a loading state — users expect a form submit to feel like a form submit.

---

## 3. Running Locally

You need Docker and nothing else.

```bash
git clone https://github.com/<your-name>/taskflow-shriya
cd taskflow-shriya/task-flow
cp .env.example .env
docker compose up --build
```

Wait for migrations to apply (a few seconds on first run), then:

- Frontend: http://localhost:3000
- API: http://localhost:8080

Stop everything with `docker compose down`. Add `-v` to also wipe the Postgres volume.

### Running without Docker

```bash
# Terminal 1 — Postgres
docker compose up postgres

# Terminal 2 — backend
cd backend
export DATABASE_URL="postgres://taskflow:taskflow@localhost:5432/taskflow?sslmode=disable"
export JWT_SECRET="dev-secret-change-me"
go run ./cmd/api

# Terminal 3 — frontend
cd frontend
npm install
npm run dev
```

Frontend dev server runs at http://localhost:5173 and talks to the API at `VITE_API_URL` (defaults to `/api`; set it in `frontend/.env.local` if your backend is elsewhere).

---

## 4. Running Migrations

Migrations run **automatically on backend start** via golang-migrate. No manual step is required.

Migration files live in [backend/migrations/](backend/migrations/). Every change has an up and a down file, numbered sequentially.

If you ever need to run them manually:

```bash
# From backend/ directory
migrate -database "$DATABASE_URL" -path ./migrations up
migrate -database "$DATABASE_URL" -path ./migrations down 1
```

---

## 5. Test Credentials

A seed script creates a user, a project, and three tasks in different statuses. It runs **automatically** on backend start (controlled by `SEED_ON_START=true` in `.env.example`).

Log in with:

```
Email:    test@example.com
Password: password123
```

To disable auto-seeding, set `SEED_ON_START=false` in your `.env`. To load it manually:

```bash
docker compose exec -T postgres \
  psql -U taskflow -d taskflow < backend/scripts/seed.sql
```

---

## 6. API Reference

All endpoints return `application/json`. Protected routes require `Authorization: Bearer <token>`.

### Error shape

```json
// 400 — validation
{ "error": "validation failed", "fields": { "email": "is required" } }

// 401
{ "error": "unauthorized" }

// 403
{ "error": "forbidden" }

// 404
{ "error": "not found" }
```

### Auth

| Method | Path              | Auth | Description                          |
| ------ | ----------------- | ---- | ------------------------------------ |
| POST   | `/auth/register`  | —    | Register. Returns `{ token, user }`. |
| POST   | `/auth/login`     | —    | Login. Returns `{ token, user }`.    |

```http
POST /auth/register
{ "name": "Jane", "email": "jane@example.com", "password": "secret123" }

201 Created
{ "token": "<jwt>", "user": { "id": "...", "name": "Jane", "email": "jane@example.com" } }
```

### Users

| Method | Path      | Description                         |
| ------ | --------- | ----------------------------------- |
| GET    | `/users`  | List all users (for assignee picker). |

### Projects

| Method | Path                       | Description                                          |
| ------ | -------------------------- | ---------------------------------------------------- |
| GET    | `/projects`                | List projects I own or have tasks in.                |
| POST   | `/projects`                | Create a project (I become the owner).               |
| GET    | `/projects/:id`            | Project details + its tasks.                         |
| PATCH  | `/projects/:id`            | Update name/description (owner only).                |
| DELETE | `/projects/:id`            | Delete project + all tasks (owner only).             |
| GET    | `/projects/:id/stats`      | Task counts by status and by assignee.               |

### Tasks

| Method | Path                          | Description                                                       |
| ------ | ----------------------------- | ----------------------------------------------------------------- |
| GET    | `/projects/:id/tasks`         | List tasks. Supports `?status=` and `?assignee=` filters.         |
| POST   | `/projects/:id/tasks`         | Create a task (I become the creator).                             |
| PATCH  | `/tasks/:id`                  | Update any task field.                                            |
| DELETE | `/tasks/:id`                  | Delete a task (project owner **or** task creator).                |

```http
POST /projects/:id/tasks
Authorization: Bearer <jwt>
{
  "title": "Design homepage",
  "description": "Wireframes + visual direction",
  "priority": "high",
  "assignee_id": "uuid-or-null",
  "due_date": "2026-04-15"
}

201 Created
{ "id": "...", "title": "Design homepage", "status": "todo", ... }
```

---

