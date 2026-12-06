# SmartBrain Face Recognition API

A Go REST API with a strictly typed TypeScript client for the SmartBrain face-recognition project.

## Technology
- Go 1.23 HTTP API with graceful shutdown
- PostgreSQL 16 and SQL migrations
- bcrypt password hashing and signed, expiring bearer tokens
- TypeScript SDK with strict type checking
- Docker Compose and GitHub Actions

## Start locally
1. Install Docker Desktop.
2. Copy `.env.example` to `.env` and set a random `JWT_SECRET` of at least 32 characters.
3. Run `docker compose up --build`.
4. Check `http://localhost:8080/health`.

The Compose setup initializes PostgreSQL using `migrations/001_init.sql`.

## API routes
| Method | Route | Authentication | Description |
|---|---|---|---|
| GET | `/health` | Public | API and database health |
| POST | `/api/v1/auth/register` | Public | Create an account |
| POST | `/api/v1/auth/login` | Public | Sign in |
| GET | `/api/v1/profile` | Bearer token | Get the current user's profile |
| POST | `/api/v1/recognitions` | Bearer token | Detect faces in a public HTTPS image URL using Clarifai |

Registration and login accept JSON. Passwords must be 8–72 characters. Password hashes are never returned. Access tokens expire after 24 hours.

## TypeScript SDK
```sh
cd sdk
npm install
npm run typecheck
npm run build
```

Use `SmartBrainClient` from `sdk/src/index.ts` to register, log in and read the authenticated profile.

## Face-recognition provider status
The original repository did not contain a recognition provider integration; it only tracked image submissions as entry counts. The new endpoint is deliberately explicit that provider recognition is not implemented yet (HTTP 501). A real provider adapter must be selected and tested before this project can claim to detect or recognize faces. Do not send biometric images to an unconfigured service.

## Production checklist
- Use managed PostgreSQL with TLS, backups and least-privilege credentials.
- Set a unique high-entropy `JWT_SECRET`; never commit production secrets.
- Set exact frontend origins in `ALLOWED_ORIGINS`.
- Put the API behind HTTPS and enforce upload limits at the ingress.
- Add a provider-specific adapter, consent flow, retention policy and biometric-data safeguards before enabling face recognition.
