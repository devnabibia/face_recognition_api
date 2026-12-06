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
| POST | `/api/v1/recognitions` | Bearer token | Detect faces in a public HTTPS image URL using the local OpenCV worker |

Registration and login accept JSON. Passwords must be 8–72 characters. Password hashes are never returned. Access tokens expire after 24 hours.

## TypeScript SDK
```sh
cd sdk
npm install
npm run typecheck
npm run build
```

Use `SmartBrainClient` from `sdk/src/index.ts` to register, log in, read the authenticated profile and call the recognition endpoint.

## Local OpenCV face detector

SmartBrain uses an open-source OpenCV Haar-cascade worker. No Clarifai account, API key, or paid inference API is required. The worker is a separate Python service under `opencv-worker/`; run it with Docker Compose alongside the Go API.

The worker accepts a public HTTPS image URL, downloads at most 10 MB, and returns normalized face bounding boxes. It does not identify a person's real-world identity or match faces against an enrolled identity database. Recognition events are recorded against the authenticated account and increment its entry count.

The Haar-cascade detector is a lightweight baseline and may miss faces or return false positives, especially with poor lighting, unusual angles, or low-resolution images. Only submit images when you have the necessary consent and lawful basis; apply appropriate biometric-data safeguards.

## Production checklist
- Use managed PostgreSQL with TLS, backups and least-privilege credentials.
- Set a unique high-entropy `JWT_SECRET`; never commit production secrets.
- Set exact frontend origins in `ALLOWED_ORIGINS`.
- Put the API behind HTTPS and enforce upload limits at the ingress.
- Add a provider-specific adapter, consent flow, retention policy and biometric-data safeguards before enabling face recognition.
