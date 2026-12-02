# Reclaim

Reclaim is a mobile documentation app for restoration crews. Crews organize jobs
and rooms, record scope and moisture readings, attach photos, and generate PDF
reports from the collected records.

The repository contains a React Native/Expo app in `mobile/` and a Go API in
`cmd/api/`. PostgreSQL stores tenant-scoped records, Clerk handles authentication,
Gotenberg generates PDFs, and Cloudflare R2 stores photos and reports.

## Local setup

Requirements: Go 1.25+, Node.js and npm, Docker, and Xcode for iOS development
or Android Studio for Android development.

1. Copy `.env.local.example` to `.env.local`. Configure your own Clerk development
   instance and Cloudflare R2 bucket. Use the local PostgreSQL and Gotenberg URLs
   from the example.
2. Run `make docker-up` to start PostgreSQL and Gotenberg.
3. Run `make dev` to start the API. In development, the API applies migrations.
4. In `mobile/`, copy `.env.local.example` to `.env.development`. Set your Clerk
   publishable key and the API URL reachable from your simulator or device.
5. Run `npm ci`, then `npm run ios` or `npm run android` to build a development
   client. Run `npm start` for subsequent sessions.

Create your own test user and organization in Clerk. Optional Maestro helpers
read `EMAIL` and `PASSWORD` from the ignored `mobile/.env.development` file;
there is no shared test password. Worktrunk helpers additionally use
`RCT_METRO_PORT` and `SIMULATOR_UDID`, populated by the repository setup hooks.

## Verification

- Backend: `go test ./...` and `go vet ./...`.
- Database integration: `make test-integration` (requires Docker).
- Mobile, from `mobile/`: `npm run lint`, `npm run typecheck`, and `npm test -- --runInBand`.

## Screenshots and configuration

The App Store screenshot set uses fictional demo records and AI-generated
job-site photos. See [the screenshot provenance](output/app-store-screenshots/README.md).
This application is retired. Its original Clerk publishable key has been removed
from the public source and history. The production environment contains a removal
marker, not a usable key. Use your own services for development, and keep keys,
passwords, reports from real customers, and local environment files out of Git.

[Product overview](docs/prd/OVERVIEW.md) · [Technical design](docs/prd/tech_spec.md)
