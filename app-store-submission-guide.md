# From TestFlight to the App Store: Step-by-Step Submission Guide

## Assumptions

- Your app is already built, signed, and uploaded to **TestFlight**.
- You have **Admin** or **App Manager** role in App Store Connect.
- Your Apple Developer Program membership is active.

---

## Phase 1: Legal & Account Setup

### Step 1: Accept required agreements

1. Go to [App Store Connect](https://appstoreconnect.apple.com/) → **Business** → **Agreements, Tax, and Banking**.
2. Accept the **Paid Applications Agreement** (required even for free apps to submit).
3. If selling apps, subscriptions, or IAPs: complete **Tax Forms** and **Banking Information**.

### Step 2: Verify your Developer Account

- Ensure your **organization name** (or individual name) is what you want shown on the App Store.
- For organizations: confirm your D-U-N-S number and legal entity are correct.

---

## Phase 2: App Information & Store Listing

### Step 3: Open your app record

1. In App Store Connect, go to **My Apps** and select your app.
2. You should already have a version in **Prepare for Submission** (e.g., `1.0`).

### Step 4: Fill in App Information

Go to **App Information** and verify:

| Field | Notes |
|-------|-------|
| **Name** | Max 30 chars; must be unique on the App Store |
| **Subtitle** | Max 30 chars; appears below the name |
| **Bundle ID** | Must match your uploaded build exactly |
| **SKU** | Internal identifier; can't be changed later |
| **Apple ID** | Auto-generated |
| **Primary Language** | The language your store page uses by default |
| **Category** | Primary required; secondary optional |
| **Content Rights** | Declare if your app contains third-party content |

### Step 5: Set Pricing & Availability

1. Go to **Pricing and Availability**.
2. Set **Price**: Free or paid tier.
3. Choose **Availability**: Select countries/regions.
4. Choose **Distribution Methods**: App Store only (default).
5. Optionally enable **Pre-Order** if you want a staged launch.

---

## Phase 3: Privacy, Compliance & Ratings

### Step 6: Complete App Privacy Details

1. Go to **App Privacy**.
2. Answer the data collection questionnaire honestly.
3. Disclose:
   - What data types you collect (contact info, location, identifiers, etc.)
   - Whether data is linked to the user's identity
   - Whether data is used for tracking
   - Third-party SDKs that collect data (e.g., analytics, crash reporting, auth providers like Clerk)
4. **This must match your Privacy Policy and your app's actual behavior.** Mismatches are a top rejection reason.

### Step 7: Add a Privacy Policy URL

- Required for all apps, even if you collect no data.
- The URL must be publicly accessible and load without login.
- Must be available in your app's primary language.
- **Also link to it inside your app** (e.g., in Settings).

### Step 8: Set the Content Rating

1. Go to **App Information** → **Age Rating**.
2. Complete the questionnaire about mature content, gambling, violence, etc.
3. This determines your app's age gate and visibility.

### Step 9: Export Compliance

1. Go to **App Information** → **Encryption**.
2. Most apps using HTTPS/TLS/secure storage answer:
   - **"Does your app use encryption?"** → Yes
   - Select the standard **BIS/ENC exemption** (ERN) if applicable.
3. Apple usually approves this automatically for standard TLS usage.

---

## Phase 4: Store Assets

### Step 10: Upload App Icon

1. Go to **App Information** → **App Icon**.
2. Upload a **1024×1024 PNG** with no transparency, no rounded corners, no borders.
3. Apple applies the mask automatically.

### Step 11: Prepare Screenshots

Apple requires screenshots for at least these iPhone sizes (as of 2025/2026):

| Size | Device Examples |
|------|-----------------|
| **6.7" Display** | iPhone 14 Pro Max, 15 Pro Max, 16 Pro Max |
| **6.5" Display** | iPhone 14 Plus, 13 Pro Max, 12 Pro Max |
| **5.5" Display** | iPhone 8 Plus, SE (older) |

- You need **2–10 screenshots per size**.
- Screenshots must show the actual app UI (no generic artwork).
- Optional: Add **App Previews** (up to 3 videos, 15–30 seconds each).
- You can use a tool like **Figma**, **Snapshot**, or Xcode simulator captures to generate all required sizes.

### Step 12: Fill in Localized Metadata

For each supported language, add:

- **Promotional Text** (max 170 chars; can be updated without a new build)
- **Description** (max 4,000 chars)
- **Keywords** (max 100 chars; comma-separated, no spaces after commas)
- **Support URL** (required)
- **Marketing URL** (optional)
- **What's New in This Version** (required for updates; for first release, optional)

---

## Phase 5: Build & Version Configuration

### Step 13: Select Your Build

1. In your version page (e.g., `1.0 Prepare for Submission`), scroll to **Build**.
2. Click the **+** button.
3. Select the build currently in TestFlight.
4. Wait for Apple's processing and any compliance questions to complete.

### Step 14: Provide Test Information for Review

Scroll to **App Review Information** and fill in:

- **Sign-in required?** If yes, provide demo credentials.
- **User Name** / **Password** for review account.
- **Contact Information** (name, email, phone).
- **Review Notes**: Explain anything non-obvious, how to reach key screens, or special hardware needed.
- **Attachment**: Upload a demo video or screenshot if a feature is hard to find.

> **Tip:** Use the test credentials from your project docs if reviewers need to sign in.

---

## Phase 6: Submit for Review

### Step 15: Final Pre-Submission Checklist

Before clicking submit, verify:

- [ ] App name, subtitle, and metadata match the actual app
- [ ] Screenshots reflect the current build UI
- [ ] Privacy policy URL works and matches privacy labels
- [ ] Demo credentials work
- [ ] No placeholder text, broken links, or unfinished features
- [ ] App doesn't crash on launch or during core flows
- [ ] Backend/API is live and reachable
- [ ] Permissions requests have clear purpose strings
- [ ] Account deletion is available in-app if users can create accounts
- [ ] ATT prompt (App Tracking Transparency) is implemented if you track users

### Step 16: Submit

1. At the top-right of the version page, click **Submit for Review**.
2. Answer any final questions (content rights, IDFA usage, encryption, etc.).
3. Confirm.

Your app's status changes to **Waiting for Review**.

---

## Phase 7: After Submission

### Step 17: Monitor Review Status

- Most submissions are reviewed within **24–48 hours**.
- Watch for messages in **App Review** → **Messages**.
- If rejected, Apple will tell you the specific guideline and how to fix it.

### Step 18: Release Options

Once approved, you can choose how the app goes live:

1. **Manual Release**: You click **Release this Version** when ready.
2. **Automatic Release**: Goes live as soon as approved.
3. **Scheduled Release**: Choose a specific date/time.

To set this: **Pricing and Availability** → **Version Release**.

---

## Expo / React Native Specific Notes

Since your app is React Native/Expo:

- Make sure `app.json` / `app.config.js` values match App Store Connect:
  - `bundleIdentifier`
  - `version`
  - `buildNumber`
- Ensure you're submitting a **production** build, not a development client.
- If using EAS Update / OTA updates, follow Expo's guidelines — updates should not surprise users or bypass review.
- Remove debug flags, staging URLs, and test accounts before archiving.
- If you used `eas build --auto-submit`, the build is already in TestFlight; you still need to complete the store listing manually in App Store Connect.

---

## Common Rejection Reasons to Avoid

| Issue | Fix |
|-------|-----|
| Crashes on launch | Test on a clean install from TestFlight |
| Placeholder content | Remove all "Lorem ipsum" and dummy data |
| Broken metadata links | Test privacy policy and support URLs |
| Misleading screenshots | Use only real app UI |
| Missing demo credentials | Provide working test account |
| Privacy labels don't match behavior | Audit data collection and SDKs |
| No account deletion | Add in-app account deletion if applicable |
| Missing ATT prompt | Add `expo-tracking-transparency` if tracking |

---

## Quick Reference Links

- [App Store Connect](https://appstoreconnect.apple.com/)
- [App Review Guidelines](https://developer.apple.com/app-store/review/guidelines/)
- [Screenshot Specifications](https://developer.apple.com/help/app-store-connect/reference/app-information/screenshot-specifications)
- [Submit an App - Apple Help](https://developer.apple.com/help/app-store-connect/manage-submissions-to-app-review/submit-an-app/)
