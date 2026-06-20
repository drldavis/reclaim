# TestFlight Launch To-Do

## 1. App Configuration
- [x] Update `app.json`: change `name` from `"mobile"` to `"Reclaim"`, update `slug`, and set a real `bundleIdentifier` (e.g. `com.yourcompany.reclaim`) — currently `com.anonymous.mobile`

## 2. Apple Developer Account
- [x] Enroll in Apple Developer Program ($99/year) at developer.apple.com
- [x] Create the App ID in the Developer Portal matching your bundle identifier
- [x] Create the app record in App Store Connect (name, primary language, bundle ID)

## 3. Environment Variables
- [x] Create `mobile/.env.production` with:
  - `EXPO_PUBLIC_CLERK_PUBLISHABLE_KEY` set to the **production** Clerk key (not dev)
  - `EXPO_PUBLIC_API_URL` set to the Railway production API URL
- [ ] Pass the env file at build time: `EXPO_ENV=production npx expo prebuild`

## 4. App Assets
- [x] Verify the icon (`mobile/assets/icon.png`) looks correct — it's 1024×1024 which is right, but confirm it's the final design
- [x] Verify splash screen (`mobile/assets/splash-icon.png`) looks correct

## 5. Missing / Incomplete Screens
- [x] **Settings screen** (`mobile/app/(app)/settings.tsx`) is a blank `View` — at minimum needs a "Sign Out" button; Apple reviewers will look for basic account management
- [x] Decide whether to show a privacy policy link in settings (required for App Store review, advisable for TestFlight)

## 6. Privacy Policy
- [ ] Write a basic privacy policy and host it at a URL (can be a simple webpage or Notion public page)
- [ ] Reference it in App Store Connect when submitting for review

## 7. Backend Production Verification
- [x] Confirm Railway API is deployed and healthy (hit the `/health` endpoint)
- [x] Confirm Clerk is configured for production (production instance, not dev) and the JWT template is set up correctly
- [x] Run `make migrate-up` against prod DB to verify migrations are applied

## 8. Local Build & Upload
- [x] Run `npx expo prebuild --clean` inside `mobile/` to regenerate the native iOS project with the updated config
- [x] Open `mobile/ios/mobile.xcworkspace` in Xcode
- [x] In Xcode → target → Signing & Capabilities: set your Apple Developer team and confirm bundle ID matches
- [x] Product → Archive
- [x] Distribute App → App Store Connect → Upload
- [x] In App Store Connect → TestFlight: add internal testers (no review needed)
- [x] For external testers: submit for Beta App Review (usually 1–2 days)

---

**Biggest blockers in order:** bundle ID → Apple Developer enrollment → production env vars. The settings screen is the only functional gap — the core user flows (sign in → jobs → rooms → items) are fully implemented.
