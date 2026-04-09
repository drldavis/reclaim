# Reclaim — Open Questions

> Questions that must be resolved before or during implementation. Each includes a suggested answer. Resolved questions should be updated with the final decision.

---

## Data Models

**Q1: What fields does a Job have at creation?**
The job's context gives strong hints: insured name, phone, address, email, date of loss, date started, insurance company, policy number, claim number, adjuster name/phone. The question is whether all of these live on the Job or some are duplicated per-document.

*Suggestion:* All of the above live on the Job record. Documents pull from the Job at render time rather than storing them redundantly. This keeps the data model clean and ensures the cover page / Demo Sheet header stays in sync.

*Decision:* TBD

---

**Q2: How are rooms handled on a job?**
The number of rooms varies per job — rooms are added during job creation and each room can have its own set of line items with quantities.

*Suggestion:* The Job record has a `rooms` JSONB array (each room has an `id` and a `name`). Rooms can be added when creating or editing a job. Room IDs in `rooms` are referenced by the `quantities` JSONB field on `line_items`.

*Decision:* Rooms are stored as a JSONB array on `jobs.rooms`. Room IDs in that array are used as keys in `line_items.quantities`. Rooms are added from the Job Detail screen — both immediately after job creation and on any return visit. Adding a room navigates to a New Room View where the user names the room and picks items before saving.

---

## Multi-Tenancy & Auth

**Q3: Does each company map to a Clerk organization?**

*Suggestion:* Yes. Each tenant is a Clerk org. Users are invited to orgs via Clerk's built-in invite flow. The backend validates the org claim from the Clerk JWT on every request.

*Decision:* TBD

---

## API Design

**Q4: What's the REST URL structure?**

*Suggestion:* Nest resources under jobs: `GET /jobs`, `POST /jobs`, `GET /jobs/{id}`, `PATCH /jobs/{id}`. Line items nest under jobs for creation and listing: `GET /jobs/{id}/line-items`, `POST /jobs/{id}/line-items`. Updates and deletes operate on the line item directly: `PATCH /line-items/{id}`, `DELETE /line-items/{id}`.

*Decision:* TBD

---

**Q5: Does the job list need pagination for MVP?**

*Suggestion:* Yes — implement basic cursor-based pagination from the start. A company doing volume will have hundreds of jobs. Retrofitting pagination later is painful.

*Decision:* TBD

---

## Infrastructure

**Q6: golang-migrate or goose for database migrations?**
The tech stack doc flags this as "pick one early."

*Suggestion:* golang-migrate. More widely used in the Go ecosystem, straightforward CLI, good Railway compatibility, no extra DSL to learn.

*Decision:* Follow suggestion

---

**Q7: How many Railway environments (dev/staging/prod)?**

*Suggestion:* Two: `staging` and `prod`. Developers run the database locally via Docker Compose; staging is the shared integration environment. A separate dev environment per developer is overkill for MVP.

*Decision:* Dev and Prod

---

## Mobile App

**Q9: What is the job creation flow?**

*Decision:* Two-phase. Phase 1: fill out job details form → `POST /jobs` → redirect to Job Detail screen. The job exists in the DB after phase 1. Phase 2: add rooms from the Job Detail screen (same screen used for all return visits). This ensures no progress is lost if a tech is interrupted mid-setup.

**Q10: How is room creation structured?**

*Decision:* New Room View is a pushed route (`/jobs/[id]/rooms/new`). The user names the room and picks items (via a bottom sheet item picker) before confirming. On confirm: `PATCH /jobs/{id}` (add room to `rooms` JSONB array) + `POST /jobs/{id}/line-items` per selected item. Back without confirming discards the in-progress room.

**Q11: Is the item picker a screen or a component?**

*Decision:* A bottom sheet component rendered inside the New Room View — not a separate route. Avoids back-navigation complexity of a pushed route.

**Q12: What state management is used for the multi-step creation flow?**

*Decision:* No Zustand draft needed. The job is saved to the DB after step 1, so the DB is the source of truth. Zustand is used only for ephemeral UI state (sheet visibility). React Hook Form handles all form state.

---

## Demo Sheet

**Q8: What is the pre-defined list of selectable line items?**
The item picker presents a fixed list of demolition/removal items (e.g., Drywall, Attic Insulation, Hardwood Floor, Carpet, etc.). Should the app ship with a hardcoded list, or should admins be able to configure it?

*Suggestion:* Ship with a hardcoded list for MVP. The `item_name` field in `line_items` stores the item name as a string — the mobile app renders a picker from the hardcoded list. Custom items can be added post-MVP.

*Decision:* Hardcoded list for MVP (83 items). Full list documented in `tech_spec.md` Section 5. The `quantities` JSONB field uses room UUIDs as keys; job-level items (PPE, haul debris, etc.) use the sentinel key `"job"`. The field is named `quantities` (not `room_quantities`) since not all entries are room-specific.
