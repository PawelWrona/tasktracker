# TaskTracker

A Jira-inspired full-stack task management application built with
Go, React, TypeScript, and PostgreSQL.

The project is being actively developed as a personal learning project
focused on backend development, REST API design, authentication,
relational databases, and cloud storage integration.

**Project status:** Work in progress.

## Screenshots

### Task Dashboard
![Task Dashboard](docs/screenshots/dashboard.png)

### Task Creation
![Task Creation](docs/screenshots/create-task.png)

### My Tasks
![My Tasks](docs/screenshots/my-tasks.png)

### User Settings
![User Settings](docs/screenshots/settings.png)

## Features

- User registration and login
- JWT authentication with access and refresh tokens
- Refresh token rotation and session management
- Password hashing using bcrypt
- Task creation, editing, and assignment
- Kanban-style task dashboard
- Task priorities, statuses, and due dates
- Task filtering and sorting
- Personal task dashboard
- User profile picture upload
- Image validation, cropping, and resizing
- Cloudflare R2 integration with presigned URLs
- PostgreSQL database migrations
- Docker-based development environment

## Tech Stack

### Backend

- Go
- net/http
- PostgreSQL
- sqlx
- JWT
- bcrypt
- AWS SDK for Go (S3-compatible API)

### Frontend

- React
- TypeScript
- Tailwind CSS
- TanStack Query
- React Router
- React Hook Form
- Vite

### Infrastructure

- Docker
- Docker Compose
- Cloudflare R2

## Architecture

```mermaid
flowchart TD
    Browser --> Frontend["React + TypeScript"]
    Frontend -->|REST API| Backend["Go API"]
    Backend --> PostgreSQL
    Backend --> R2["Cloudflare R2"]
    R2 -. Presigned URLs .-> Browser
```

## Getting Started

### Prerequisites

- Git
- Docker
- Docker Compose v2
- Cloudflare R2 bucket and API credentials
  (required for avatar storage)

Go, Node.js, and PostgreSQL run inside Docker containers,
so they do not need to be installed separately.

### 1. Clone the repository

```bash
git clone --branch dev https://github.com/PawelWrona/tasktracker.git
cd tasktracker
```

### 2. Configure environment variables

```bash
cp .env.example .env
```

Set your database credentials, JWT secret, and Cloudflare R2
configuration in the `.env` file.

Never commit the `.env` file or real API credentials.

### 3. Start PostgreSQL

```bash
docker compose up -d --wait db
```

### 4. Apply database migrations

For a fresh database, run the following command
from the repository root:

```bash
cat backend/migrations/*.up.sql | \
  docker compose exec -T db sh -c \
  'psql -v ON_ERROR_STOP=1 --single-transaction -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f -'
```

Do not repeat this step for an already initialized database.

### 5. Start the application

```bash
docker compose up --build -d
```

### 6. Open the application

- Frontend: http://localhost:5173
- Backend API: http://localhost:8080
- Registration: http://localhost:5173/register

Create an account to start using the application.

### View application logs

```bash
docker compose logs -f
```

### Stop the application

```bash
docker compose down
```

## Project Structure

```text
tasktracker/
├── backend/
│   ├── apiserver/
│   ├── avatar/
│   ├── cmd/
│   ├── config/
│   ├── database/
│   ├── migrations/
│   ├── storage/
│   └── store/
├── frontend/
│   ├── public/
│   └── src/
├── docs/
│   └── screenshots/
├── .env.example
├── docker-compose.yml
└── README.md
```

## Roadmap

- [ ] Project and team management
- [ ] Role-based authorization
- [ ] Task comments and activity history
- [ ] Automated backend tests
- [ ] Integration tests
- [ ] CI/CD pipeline
- [ ] Production deployment

## Purpose

This project is my main learning environment for developing
practical skills in Go and full-stack software engineering.

The focus is on understanding backend architecture, database
design, authentication, API development, and building
maintainable applications rather than reproducing every
feature of Jira.