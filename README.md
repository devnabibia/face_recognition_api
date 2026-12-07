# SmartBrain — Face Analysis Workspace

SmartBrain is a modular computer-vision workspace backed by a Go API, PostgreSQL and a self-hosted Python worker. It provides face-region detection, common-object detection, document OCR and lightweight image-quality insights. Face detection does not identify a person, verify identity, or match a face to an enrolled identity.

## Product components

- **Web app** — React + TypeScript + Vite dashboard with registration, sign-in, account overview, face-analysis screen, session activity and settings.
- **API** — Go 1.23 REST service with PostgreSQL persistence, bcrypt authentication and signed 24-hour bearer tokens.
- **Vision worker** — Python FastAPI with modular OpenCV face/object analyzers, Tesseract OCR and shared image validation.
- **SDK** — strict TypeScript client for authentication, profile and detection endpoints.
- **Infrastructure** — Docker Compose for local development and GitHub Actions for Go, SDK and web build checks.

## Local development

1. Install Docker Desktop and Node.js 22+.
2. Copy `.env.example` to `.env` and set a random `JWT_SECRET` of at least 32 characters.
3. Start the database, API and detector:

```sh
docker compose up --build
```

4. In another terminal, run the web application:

```sh
cd web
cp .env.example .env
npm install
npm run dev
```

5. Open http://localhost:5173. The web app uses `VITE_API_URL` (default: `http://localhost:8080`).

The Compose setup initializes PostgreSQL using `migrations/001_init.sql`.

## API routes

| Method | Route | Authentication | Description |
|---|---|---|---|
| GET | `/health` | Public | Readiness check for API and database |
| GET | `/health/details` | Public | Independent API, database and OpenCV worker status |
| POST | `/api/v1/auth/register` | Public | Create an account |
| POST | `/api/v1/auth/login` | Public | Sign in |
| GET | `/api/v1/profile` | Bearer token | Get the current user's profile and role |
| GET | `/api/v1/account/export` | Bearer token | Export the signed-in user's profile, analysis history, security events and current consent state as JSON |
| GET | `/api/v1/sessions` | Bearer token | List the signed-in user's active device sessions |
| DELETE | `/api/v1/sessions/{id}` | Bearer token | Revoke one of the signed-in user's sessions |
| POST | `/api/v1/auth/logout` | Bearer token | Revoke the current session immediately |
| DELETE | `/api/v1/account` | Bearer token + current password | Permanently delete the signed-in account and related rows after confirmation |
| PATCH | `/api/v1/profile` | Bearer token | Update the current user's display name |
| GET | `/api/v1/security/events` | Bearer token | Read the latest 50 account security events |
| GET | `/api/v1/admin/users` | Admin bearer token | Read the latest 200 user accounts |
| GET | `/api/v1/admin/security-events` | Admin bearer token | Read the latest 200 security events |
| GET | `/api/v1/admin/metrics` | Admin bearer token | Aggregate account, analysis and security metrics |
| PATCH | `/api/v1/admin/users/{id}/status` | Admin bearer token | Suspend or reactivate a standard account |
| GET | `/api/v1/admin/export/users.csv` | Admin bearer token | Export account records as CSV |
| GET | `/api/v1/recognitions` | Bearer token | Read the latest 100 recognition events with face counts and image dimensions for the signed-in user |
| POST | `/api/v1/recognitions` | Bearer token | Detect faces in a multipart image file upload (`file` field; JPG, PNG or WebP; max 10 MB) |
| POST | `/api/v1/vision/objects` | Bearer token | Detect supported VOC object classes; persist summary metadata only |
| POST | `/api/v1/vision/ocr` | Bearer token | Extract document text; return text to the caller without storing it |
| GET | `/api/v1/vision/events` | Bearer token | Read the signed-in user's object/OCR analysis summaries |
| GET | `/api/v1/vision/analytics` | Bearer token | Read account-scoped totals, average processing time and daily activity |

Passwords must be 8–72 characters. Password hashes are never returned. Access tokens expire after 24 hours.

## Web deployment

Deploy the `web` directory as a Vite static site. Set `VITE_API_URL` to the public Go API URL at build time. Configure the API's `ALLOWED_ORIGINS` to include the exact deployed web origin. Do not put database credentials or JWT secrets in web environment variables.

## SDK

```sh
cd sdk
npm install
npm run typecheck
npm run build
```

## Detection worker

The worker accepts raw JPG, PNG or WebP image bytes from the authenticated Go API (up to 10 MB). It exposes separate face, object and OCR routes, processes images in memory and does not retain source images. The face detector does not identify real-world identities or match faces against a gallery. Haar-cascade detection is a lightweight baseline and can miss faces or return false positives depending on image quality, angle and lighting.

## Important product boundary and roadmap

The dashboard currently exposes account management and face-region detection. Identity enrollment, face embeddings, one-to-one verification, one-to-many identification, image upload/storage, durable event history, admin controls and production biometric governance are **not yet implemented**. They must not be represented as available features.

Before any biometric matching is added, the project needs a documented lawful basis and explicit consent flow, purpose limitation, secure template storage, deletion/export controls, retention limits, access auditing, liveness/anti-spoofing evaluation and a human review path. Do not use face matching as the sole basis for consequential decisions.

## Production checklist

- Use managed PostgreSQL with TLS, backups and least-privilege credentials.
- Set a unique high-entropy `JWT_SECRET`; never commit production secrets.
- Set exact frontend origins in `ALLOWED_ORIGINS` and comma-separated administrator emails in `ADMIN_EMAILS`.
- Set the same high-entropy secret in API `VISION_WORKER_API_KEY` and worker `WORKER_API_KEY`. Worker analysis routes reject requests without the shared bearer key; its health endpoint reports unavailable until the key is configured.
- Put the API behind HTTPS and enforce request/image limits at ingress.
- Authentication endpoints are protected by a per-process IP rate limiter (10 attempts/minute); use an edge/WAF or shared rate-limit store for multi-instance deployments.
- Security headers are applied to API responses. The API records successful registration, failed sign-in attempts for known accounts, repeated-failure alerts, session revocations and administrator account-status changes. The admin dashboard exposes aggregate metrics, CSV export, and suspend/reactivate controls for standard accounts. Administrator accounts cannot be suspended through this endpoint. Account status is checked on authenticated API requests, so suspending an account also blocks its existing bearer token. Failed sign-in events are scoped to known accounts; unknown emails receive the same generic authentication error to reduce account enumeration. Device-session records store the connecting IP address and user-agent so account owners can review signed-in devices. The in-memory rate limiter is per instance: use an edge/WAF or shared rate-limit store for multi-instance deployments.


## Administration and monitoring

The administrator allowlist is configured with comma-separated email addresses in `ADMIN_EMAILS`. Admin APIs require an authenticated token and an allowlisted account. The console provides:

- Account totals, suspended-account totals, analysis counts and 24-hour security activity.
- Suspend/reactivate controls for non-administrator accounts.
- CSV export of account metadata.
- Security audit events, including failed logins for known accounts and repeated-failure alerts.

The API adds the `users.status` column automatically when it connects to PostgreSQL. Existing accounts default to `active`. The API checks this status for each authenticated request; suspension therefore invalidates access from already-issued bearer tokens.

## Biometric feature boundary

Face enrollment, biometric embeddings, identity matching and liveness/anti-spoofing are not enabled by this release. The current OpenCV Haar-cascade worker detects face regions only. Do not treat its output as identity verification. A production matching implementation still requires a selected and validated embedding model, consent-gated enrollment, encrypted template storage, revocation/deletion and retention workflows, liveness evaluation, threshold calibration, bias/false-match testing and human review. Consent by itself does not create an enrolled biometric profile.


## Mobile app (installable PWA)

The web client is configured as an installable Progressive Web App (PWA):

- On Android, open the deployed HTTPS site in Chrome and choose **Install app** or **Add to Home screen**.
- On iPhone/iPad, open the deployed HTTPS site in Safari, choose **Share**, then **Add to Home Screen**.
- The mobile layout uses a compact bottom navigation, safe-area spacing and touch-sized controls.
- The service worker caches the app shell for faster repeat launches. Authenticated API data and biometric images are deliberately not cached.

The face-analysis API accepts authenticated image file uploads; images are processed in memory and are not cached by the PWA. Native camera capture and offline recognition are not supported. Camera access requires HTTPS and an explicit user action/permission.


## Simple workspace improvements

The web app includes a compact in-app activity notification panel, searchable and filterable recent activity, a daily activity count, editable display name, dark/light appearance preference, a basic help panel and an API/database health indicator. The health indicator checks the Go API, PostgreSQL and Python detector separately through the Go API's `/health` endpoint. Theme preference is stored locally in the browser. Notification items are derived from the signed-in user's recent recognition history and are not push notifications.


## Workspace polish

The analysis screen previews a selected local image file before submission, reports its pixel dimensions and warns when the preview is low resolution. JPG, PNG and WebP files up to 10 MB are accepted. Users must confirm they have permission and a lawful basis before submitting. The Go API validates the file signature and size, then forwards the image bytes to the OpenCV worker. The image is processed for that request and is not retained in persistent storage. Activity history can be exported as CSV, and a first-time onboarding note explains the workflow. Settings includes active device-session listing, per-device revocation and current-device sign-out. Session records are server-side and revocation invalidates the token. Camera capture is not implemented.


## Account privacy controls

- **Data export:** signed-in users can download a JSON export of their profile, recognition history, security events and current biometric-consent state from Settings.
- **Account deletion:** signed-in users must provide their current password and type `DELETE MY ACCOUNT`. Related account rows are removed through database foreign-key cascades. This action is irreversible.
- Exports intentionally exclude password hashes, authentication tokens and other users' information.
- **Session management:** access tokens expire after 24 hours and are tied to persistent server-side session records. Users can list and revoke active sessions from Settings.

## Operational health

The Go API's `GET /health` endpoint is a readiness check. `GET /health/details` independently probes PostgreSQL and the configured Python worker's `/health` endpoint with short timeouts and always reports the API process as online when it can respond. The frontend displays API, database and worker states individually.

## Verification scope

GitHub Actions runs Go tests and vet, Python worker tests, a full worker Docker build and model/OCR smoke test, TypeScript SDK typechecking/build, and the Vite production build on pull requests and pushes to `main`. Automated browser end-to-end coverage and a full production biometric validation suite remain follow-up work.


## Device sessions and privacy endpoints

Every successful registration or login creates a database-backed session. Authenticated requests validate that the session is still active, so revoking a session blocks its bearer token immediately. Users can list active sessions, inspect browser/user-agent and IP details, revoke another device, or sign out the current device. Session records are deleted with the account. Personal data export includes session history but never includes raw bearer tokens or token hashes.

The `user_sessions` table is created automatically by the API on startup and is also defined in `migrations/004_user_sessions.sql` for migration tooling. Session expiry is 24 hours. Expired records may be retained for audit/export until account deletion; they are excluded from the active-session list.


## Detection insights and activity analytics

Detection responses include the detected face count, normalized bounding boxes, source image dimensions and the Haar-cascade model label. No confidence score is fabricated because the current Haar-cascade implementation does not provide a calibrated confidence value. The Activity view retains only non-image summary metadata (face count and image dimensions), supports a seven-day filter and CSV export. The Overview shows a seven-day activity chart and average detected faces per image based on the latest 100 events. Users can download a locally annotated PNG from the analysis screen; annotation is drawn in the browser from the selected local file and is not sent back to the API. The API adds the three summary columns automatically on startup; `migrations/005_detection_insights.sql` documents the same schema change.


## Image-quality insights

Every face-analysis response includes a lightweight quality summary calculated in the OpenCV worker: grayscale brightness, contrast (standard deviation), and sharpness (Laplacian variance). The dashboard displays these measurements and simple heuristic flags for images that may be dark, overexposed, low-contrast or soft. These are explainable image statistics, not model confidence, not a calibrated quality score and not a guarantee that face detection will succeed. Measurements are calculated in memory; no additional image data is persisted.


## Modular analysis worker architecture

The Python worker is split into independent analyzer modules:

- `analyzers/image.py` validates and decodes image bytes once, applying shared file-size and pixel-count limits.
- `analyzers/faces.py` performs face-region detection only.
- `analyzers/quality.py` calculates explainable brightness, contrast and sharpness heuristics.

CPU-bound image work runs in a thread pool so an individual analysis does not block the FastAPI event loop. Worker responses are marked `no-store`, include a request ID, and use generic error messages for unexpected failures. The worker test suite checks image decoding, invalid inputs and quality output. New capabilities should be added as separate analyzers with independent tests and API routes rather than expanding the face detector into one tightly coupled module.

## Vision studio capabilities

The Vision Studio exposes three independent analysis modes:

- **Face detection:** OpenCV Haar-cascade face-region detection. It does not identify people.
- **Object detection:** OpenCV DNN with the pretrained MobileNet-SSD VOC model. The model recognizes a limited set of 20 common VOC classes (for example people, cars, bicycles, dogs and bottles); it is not a general-purpose detector for every object.
- **Document OCR:** Tesseract OCR extracts visible text and word-level boxes from receipts, forms and document photos. OCR can make mistakes, especially on blurred, skewed or low-contrast images. Users should review extracted text before relying on it.

The Docker worker image installs Tesseract and downloads the MobileNet-SSD model files during image build. The object detector is reported as unavailable rather than returning fabricated results if model files are missing. The OCR engine is independently checked by the worker health endpoint.

## Vision analytics and data handling

The authenticated Go API records account-scoped analysis metadata for object detection and OCR: capability, result count, image dimensions, processing duration and timestamp. Extracted OCR text, original images and object crops are not written to PostgreSQL. OCR text is returned only in the immediate API response. The account export includes vision analysis summaries but excludes extracted text. Users can inspect their combined face/object/OCR activity and export a local CSV from the Activity page.

The worker uses one shared image decoder with a 10 MB byte limit and 25-megapixel limit. CPU-heavy processing is dispatched off the FastAPI event loop. Worker responses use no-store cache headers and a request ID. The Python test suite runs in CI alongside Go, SDK and web checks.

The object detector uses the [MobileNet-SSD VOC implementation](https://github.com/chuanqi305/MobileNet-SSD), whose published model is evaluated on VOC0712. Its class coverage and accuracy are limited by that training dataset; do not treat detections as ground truth or use them as the sole basis for consequential decisions.


## Private worker communication

The Python worker's analysis routes are not public APIs. They require a bearer key shared only between the Go API and the worker. Configure the same randomly generated secret as `VISION_WORKER_API_KEY` on the Go API and `WORKER_API_KEY` on the worker. Keep it out of the frontend, source control, logs and user-facing error messages. The worker health endpoint remains public for service monitoring but reports a failed readiness status if the shared key is missing.
