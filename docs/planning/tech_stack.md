# Reclaim — Tech Stack Decisions

## Platform
- **Mobile:** React Native (Expo managed workflow) — iOS + Android
- **Backend:** Go (REST API)
- **Deployment:** Railway

---

## Backend

| Concern | Decision | Notes |
|---|---|---|
| Language | Go | |
| API Style | REST | Better HTTP caching on mobile; simpler for MVP |
| Database | PostgreSQL (Railway managed) | |
| ORM/Query Builder | sqlc | Type-safe, compile-time SQL, zero deps |
| Migrations | golang-migrate or goose | Pick one early |
| Auth | Clerk (`clerk-sdk-go`) | Multi-tenant org support; JWT validation server-side |
| File Storage | Cloudflare R2 | Zero egress fees; S3-compatible; presigned URLs |
| PDF Generation | Gotenberg (Railway sidecar) | HTML→PDF via headless Chrome; forms are too complex for coordinate-based layout |
| Logging | `log/slog` (stdlib, Go 1.21+) | Structured JSON logs; Railway log viewer sufficient for MVP |
| Error Tracking | Sentry (`sentry-go`) | |
| Testing | testify + mockery | mockery auto-generates mocks from interfaces |

---

## Mobile (React Native / Expo)

| Concern | Decision | Notes |
|---|---|---|
| Navigation | Expo Router | File-based routing; native to Expo managed workflow |
| Server State | TanStack Query | Caching, background sync, optimistic updates |
| Client State | Zustand | UI state (modals, camera, form steps) |
| Forms | React Hook Form | Fewer re-renders than Formik; actively maintained |
| Camera | expo-camera | Stays in managed workflow; sufficient for basic photo capture |
| Push Notifications | Expo Push Notifications | Zero setup in managed workflow |
| Testing | Jest + React Native Testing Library | Unit/integration; Detox for critical E2E flows |

---

## CI/CD

| Concern | Decision | Notes |
|---|---|---|
| Pipeline | GitHub Actions | |
| Mobile Builds | EAS Build (`expo/expo-github-action@v8`) | Async builds; can take 10+ min |
| Backend Deploy | Railway CLI (`RAILWAY_TOKEN` secret) | |

---

## Deferred / Out of Scope for MVP

- Offline mode (would require SQLite + sync queue + Expo TaskManager)
- react-native-vision-camera (requires ejecting from managed workflow)
- Grafana Cloud / Datadog (overkill until scale demands it)
- GraphQL (revisit post-MVP if over/under-fetching becomes a problem)
