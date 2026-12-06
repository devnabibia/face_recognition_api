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

## Face-recognition provider

The API includes a Clarifai workflow adapter for face-region detection. Configure a Clarifai workflow that returns face bounding boxes.

1. Create a Clarifai account and application, then create a Personal Access Token (PAT).
2. Set `RECOGNITION_API_URL` to the workflow results endpoint:
   `https://api.clarifai.com/v2/users/USER_ID/apps/APP_ID/workflows/WORKFLOW_ID/results`
3. Set `RECOGNITION_API_KEY` to the PAT. Keep it server-side; never expose it in the TypeScript SDK or frontend.
4. Restart the API and call the authenticated recognition route with a publicly reachable HTTPS image URL.

The endpoint returns the number of detected face regions and normalized bounding boxes. It does not identify a person's real-world identity or match faces against an enrolled identity database. Recognition events are recorded against the authenticated account and increment its entry count.

The submitted image URL must use HTTPS and must not point to localhost or a private IP address. Clarifai fetches the image remotely. Only submit images when you have the necessary consent and lawful basis, and review the provider's data handling and retention terms before using biometric data.

See [Clarifai workflow inference](https://docs.clarifai.com/create/workflows/inference/) and [Clarifai authorization](https://docs.clarifai.com/control/authentication/authorize/).

## Production checklist
- Use managed PostgreSQL with TLS, backups and least-privilege credentials.
- Set a unique high-entropy `JWT_SECRET`; never commit production secrets.
- Set exact frontend origins in `ALLOWED_ORIGINS`.
- Put the API behind HTTPS and enforce upload limits at the ingress.
- Add a provider-specific adapter, consent flow, retention policy and biometric-data safeguards before enabling face recognition.
