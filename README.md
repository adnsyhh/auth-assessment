# SecureAuth – Authentication System

A fullstack authentication application built with Go, Gin, PostgreSQL, React, and Docker.

## Features

### Authentication

- User registration with email, username, and password.
- Login using email or username.
- Secure password hashing using Argon2id.
- Session-based authentication using HTTP-only cookies.
- User logout.
- Maximum of 2 active sessions per account.
- Automatic revocation of the oldest session when a third login occurs.

### User Profile

- Authenticated users can access their own profile.
- Profile information includes user ID, email, username, and role.

### Admin

- First admin account is automatically created during application startup.
- Admin can view the registered user list.
- Admin can view user session status (Online/Offline).
- Admin can force logout all sessions belonging to another user.

## Tech Stack

| Component        | Technology              |
| ---------------- | ----------------------- |
| Backend          | Go, Gin                 |
| Database         | PostgreSQL 17           |
| Database Driver  | pgx                     |
| Frontend         | React, TypeScript, Vite |
| Styling          | CSS                     |
| Web Server       | Nginx                   |
| Containerization | Docker, Docker Compose  |
| Password Hashing | Argon2id                |

## Project Structure

```text
auth-assessment/
├── database/
│   └── db.go
├── handlers/
│   ├── admin_handler.go
│   ├── auth_handler.go
│   └── profile_handler.go
├── middleware/
│   ├── admin_middleware.go
│   └── auth_middleware.go
├── migrations/
│   ├── 001_create_users_and_sessions.sql
│   └── migrate.go
├── models/
│   └── user.go
├── services/
│   ├── auth_service.go
│   ├── session_service.go
│   └── user_service.go
├── frontend/
│   ├── src/
│   │   ├── services/api.ts
│   │   ├── App.tsx
│   │   ├── App.css
│   │   └── index.css
│   ├── nginx/
│   │   └── default.conf
│   └── Dockerfile
├── .dockerignore
├── .env.example
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── main.go
```

## Requirements

Make sure the following tools are installed:

- Git
- Docker Desktop with Docker Compose

No separate Go, Node.js, or PostgreSQL installation is required when running the application through Docker Compose.

## Installation and Running

Clone the repository:

```bash
git clone https://github.com/adnsyhh/auth-assessment.git
cd auth-assessment
```

Create the environment file:

```bash
cp .env.example .env
```

On Windows PowerShell, use:

```powershell
Copy-Item .env.example .env
```

Start the application:

```bash
docker compose up -d --build
```

Docker Compose automatically:

1. Starts the PostgreSQL database.
2. Waits for the database health check.
3. Builds and starts the Go backend.
4. Runs database migrations automatically.
5. Creates the initial admin account if one does not exist.
6. Builds and starts the React frontend using Nginx.

### Application URLs

| Service      | URL                              |
| ------------ | -------------------------------- |
| Frontend     | http://localhost:3000            |
| Backend      | http://localhost:8080            |
| Health Check | http://localhost:8080/api/health |

To stop the application:

```bash
docker compose down
```

Database data is persisted using a Docker volume.

**Note:** Do not use `docker compose down -v` unless you intentionally want to delete the database volume and its data.

## Initial Admin Account

The initial admin account is configured through environment variables:

```env
ADMIN_EMAIL=admin@example.com
ADMIN_USERNAME=admin
ADMIN_PASSWORD=ChangeThisAdminPassword123!
```

These are example credentials from `.env.example`. Change the password in `.env` before running the application in any environment where security matters.

The admin account is created automatically during backend startup. If an admin account already exists, the bootstrap process does not create another one or reset its password.

## API Endpoints

All endpoints use the `/api` prefix.

### Authentication

| Method | Endpoint             | Description                   | Access        |
| ------ | -------------------- | ----------------------------- | ------------- |
| POST   | `/api/auth/register` | Register a new account        | Public        |
| POST   | `/api/auth/login`    | Login using email or username | Public        |
| POST   | `/api/auth/logout`   | Logout current session        | Authenticated |

### Profile

| Method | Endpoint       | Description                           | Access        |
| ------ | -------------- | ------------------------------------- | ------------- |
| GET    | `/api/profile` | Retrieve authenticated user's profile | Authenticated |

### Admin

| Method | Endpoint                            | Description                             | Access |
| ------ | ----------------------------------- | --------------------------------------- | ------ |
| GET    | `/api/admin/users`                  | Retrieve all users                      | Admin  |
| POST   | `/api/admin/users/:id/force-logout` | Revoke all sessions belonging to a user | Admin  |

### Health Check

| Method | Endpoint      | Description            | Access |
| ------ | ------------- | ---------------------- | ------ |
| GET    | `/api/health` | Check API availability | Public |

Authentication uses an HTTP-only cookie named `auth_session`.

## Technical Decisions

### Password Storage

Passwords are hashed using Argon2id rather than stored as plaintext.

The implementation uses:

- Memory: 64 MiB
- Iterations: 3
- Parallelism: 2
- Salt: 16 bytes
- Hash length: 32 bytes

Each password receives a randomly generated salt. Password verification uses a constant-time comparison.

### Session Management

Sessions use randomly generated 32-byte tokens.

The raw token is sent to the client through an HTTP-only cookie, while only its SHA-256 hash is stored in PostgreSQL.

Session configuration:

- Session lifetime: 7 days.
- Maximum active sessions: 2 per user.
- When a third login occurs, the oldest active session is revoked.

A database transaction and row-level locking (`SELECT ... FOR UPDATE`) are used to serialize concurrent session creation for the same user.

### Authorization

Authentication middleware validates the session against the database on each protected request.

Admin middleware retrieves the user's role from the database before allowing access to admin endpoints.

The frontend's role-based interface is only for presentation. Actual authorization is enforced by the backend.

### Database Migration

SQL migration files are embedded into the Go application and executed automatically during startup.

Applied migrations are recorded in the `schema_migrations` table to prevent already-applied migrations from running again.

## Implementation Notes

### 1. How are passwords securely stored?

Passwords are stored as Argon2id hashes with randomly generated salts.

Argon2id is a password hashing algorithm designed to make brute-force attacks more expensive. The original plaintext password is never stored in the database.

### 2. What defines an active session, and where is the maximum session limit enforced?

A session is considered active when:

- Its `revoked_at` value is NULL.
- Its `expires_at` value is later than the current database time.

The maximum of two active sessions is enforced in the backend `SessionService.CreateSession()` method.

A transaction locks the corresponding user row before counting active sessions. If two active sessions already exist, the oldest one is revoked before the new session is inserted.

This prevents concurrent login requests from bypassing the session limit.

### 3. What happens if a session token is stolen? How can an admin respond?

A stolen session token could be used by another party until it expires or is revoked.

The system reduces exposure by:

- Using HTTP-only cookies.
- Storing only SHA-256 token hashes in the database.
- Limiting session lifetime to seven days.
- Allowing users to revoke their current session through logout.
- Allowing admins to revoke all sessions belonging to a user.

When an admin performs a force logout, the affected user's sessions become invalid. Subsequent authenticated requests are rejected because the backend checks session validity against the database.

### 4. What are two weaknesses of this implementation?

**First: Session cookies can still be replayed if stolen.**

HTTP-only cookies prevent JavaScript from directly reading the token, but they do not prevent every form of session theft. The current local configuration also uses HTTP and does not enable the Secure cookie flag.

For production, HTTPS, Secure cookies, appropriate CSRF protection, and additional session security controls should be implemented.

**Second: Online status is an approximation based on active sessions.**

The Online/Offline indicator is calculated from unrevoked and unexpired sessions. It does not represent real-time user activity or an active connection.

A user may appear Online even when they have closed the browser, as long as their session remains valid.

### 5. How would you implement logout from all devices for a user?

The existing `SessionService.RevokeAllUserSessions()` method already supports revoking every session belonging to a user.

To support user-initiated logout from all devices, I would:

1. Add a new authenticated endpoint, for example `POST /api/auth/logout-all`.
2. Create a handler that retrieves the authenticated user's ID from the middleware context.
3. Call `RevokeAllUserSessions()` using that user ID.
4. Clear the current authentication cookie.
5. Return a success response.

This allows a user to invalidate all of their active sessions without requiring administrator access.

## AI Usage Disclosure

ChatGPT (OpenAI) was used as an AI-assisted development tool for:

- Understanding the assessment requirements.
- Discussing backend architecture and authentication implementation.
- Reviewing code and identifying potential security and implementation issues.
- Troubleshooting development and Docker configuration.
- Assisting with technical documentation.

The implementation was tested locally using Docker Compose and Thunder Client.
