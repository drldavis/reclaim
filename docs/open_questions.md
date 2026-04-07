# Reclaim — Open Questions

> Questions that must be resolved before or during implementation. Each includes a suggested answer. Resolved questions should be updated with the final decision.

---

## Data Models

**Q1: What fields does a Job have at creation?**
The Daily Log header gives strong hints: insured name, phone, address, email, date of loss, date started, insurance company, policy number, claim number, adjuster name/phone. The question is whether all of these live on the Job or some are duplicated per-document.

*Suggestion:* All of the above live on the Job record. Documents pull from the Job at render time rather than storing them redundantly. This keeps the data model clean and ensures the cover page / Daily Log header stays in sync.

*Decision:* TBD

---

**Q2: What fields does a Task have beyond photos?**
User flows mention "task type, description, location in property" as possibilities.

*Suggestion:* Task has: `type` (enum), `description` (free text), `location` (free text — room or area name), `photos` (one or more). The type enum covers industry-standard line items (e.g. "demo", "equipment placement", "moisture reading", "containment"). Starting with a fixed list avoids a custom form builder.

*Decision:* TBD

---

**Q3: Is there a fixed enum of task types, or free text?**

*Suggestion:* Fixed enum for MVP. Easier to filter/group in the future, and field techs don't need a blank text box. Add an "Other" escape hatch with a required description.

*Decision:* TBD

---

## Documents

**Q4: Is the Daily Log one document per job, or one per day?**
The form structure has a running log (daily rows) but the top section is job-level info filled out once.

*Suggestion:* One document per job. The daily rows are dynamic row entries within it, not separate records.

*Decision:* TBD

---

**Q5: Are the Work Authorization, Health Disclosure, and Early Equipment Removal checkboxes on the Daily Log their own documents, or just checkboxes?**

*Suggestion:* Treat them as checkboxes on the Job record for now (not separate documents). If they need to become standalone documents pre-MVP, they're simple enough to add. Avoids unnecessary document complexity.

*Decision:* TBD

---

**Q6: How are rooms handled on the Demo Sheet?**
The number of rooms varies per job — the Demo Sheet has one column per room.

*Suggestion:* The Job record has a `rooms` list (each room has a name). The Demo Sheet document reads from the job's room list to build its columns. Rooms can be added when creating or editing a job.

*Decision:* TBD

---

**Q7: How many moisture point boxes does the Moisture Point document have?**
The description says the number varies by job.

*Suggestion:* Moisture points are dynamic rows the tech adds as needed. Store them as child records of the Moisture Point document, similar to how daily rows work on the Daily Log.

*Decision:* TBD

---

## Sign-Off & Locking

**Q8: Does packet generation require all tasks to be signed off, or can you generate at any point?**

*Suggestion:* Allow generation at any point, but show a warning if unsigned tasks exist. This is more practical — partial packets happen in the real world, and blocking generation is a frustrating UX.

*Decision:* TBD

---

**Q9: Can a task be edited after sign-off?**

*Suggestion:* No — sign-off locks the task. If changes are needed, the sign-off should be revocable by the person who signed (or any user in MVP). This preserves the integrity of what was approved while not creating a dead end.

*Decision:* TBD

---

**Q10: Can a document be edited after it's been saved?**

*Suggestion:* Yes, documents remain editable until the packet is generated. After packet generation, lock the documents that were included. This mirrors how the real workflow works — you finalize everything when you submit.

*Decision:* TBD

---

**Q11: Does sign-off require a drawn/typed signature, or is "Approved by [Name] on [Date]" sufficient?**
Relevant for insurance company acceptance.

*Suggestion:* Use "Approved by [Name] on [Date]" as a text field in the PDF for MVP. Significantly simpler to implement (no signature pad component, no embedded signature image in PDF), and likely acceptable to most carriers for documentation purposes. Validate with a real customer before investing in a signature pad.

*Decision:* TBD

---

## Multi-Tenancy & Auth

**Q12: Does each company map to a Clerk organization?**

*Suggestion:* Yes. Each tenant is a Clerk org. Users are invited to orgs via Clerk's built-in invite flow. The backend validates the org claim from the Clerk JWT on every request.

*Decision:* TBD

---

**Q13: Sign-off is described as a "PM" action, but the overview says no role separation in MVP. Is sign-off available to any authenticated user?**

*Suggestion:* Yes — any user can sign off in MVP. Record the signer's name and timestamp, but don't enforce a role check. Add roles post-MVP if needed.

*Decision:* TBD

---

## Photos

**Q14: How does photo upload work — presigned URL or backend proxy?**

*Suggestion:* Client uploads directly to R2 via a presigned URL. The backend generates the presigned URL, the client uploads directly, then calls back to the backend to record the resulting R2 object key against the task. This avoids routing potentially large files through the Railway instance.

*Decision:* TBD

---

**Q15: Are photos stored per-task or per-job?**

*Suggestion:* Per-task. Each photo record has a `task_id` and an `r2_object_key`. This makes it straightforward to include the right photos when generating the packet.

*Decision:* TBD

---

## Submission Packet

**Q16: What exactly is in the submission packet, and in what order?**

*Suggestion:* Cover page (job info summary) → Daily Log → Demo Sheet → Moisture Point → Equipment Log → Task photo pages (one section per task, with task details + photos). This mirrors how actual insurance submissions are organized.

*Decision:* TBD

---

**Q17: How is the completed packet accessed and shared?**
MVP says delivery mechanism is out of scope, but the user still needs to access it.

*Suggestion:* The generated PDF is stored in R2. The app presents a "View PDF" button (opens in in-app browser / share sheet) and a "Share" button (native share sheet to send via text, email, etc.). No email integration needed — the user handles delivery themselves.

*Decision:* TBD

---

## API Design

**Q18: What's the REST URL structure?**

*Suggestion:* Nest resources under jobs: `GET /jobs`, `POST /jobs`, `GET /jobs/{id}`, `POST /jobs/{id}/tasks`, `POST /jobs/{id}/documents`, `POST /jobs/{id}/generate-packet`. Photos attach to tasks: `POST /tasks/{id}/photos`.

*Decision:* TBD

---

**Q19: Does the job list need pagination for MVP?**

*Suggestion:* Yes — implement basic cursor-based pagination from the start. A company doing volume will have hundreds of jobs. Retrofitting pagination later is painful.

*Decision:* TBD

---

## Infrastructure

**Q20: golang-migrate or goose for database migrations?**
The tech stack doc flags this as "pick one early."

*Suggestion:* golang-migrate. More widely used in the Go ecosystem, straightforward CLI, good Railway compatibility, no extra DSL to learn.

*Decision:* Follow suggestion

---

**Q21: How many Railway environments (dev/staging/prod)?**

*Suggestion:* Two: `staging` and `prod`. Developers run the database locally via Docker Compose; staging is the shared integration environment. A separate dev environment per developer is overkill for MVP.

*Decision:* Dev and Prod

---

## PDF Generation

**Q22: Where do the HTML templates for Gotenberg live, and what's the templating strategy?**

*Suggestion:* Templates live in the repo as Go `html/template` files, embedded into the binary with `//go:embed`. The backend renders them server-side before sending to Gotenberg. Keeps templates version-controlled, avoids a separate template management system, and makes local development easy.

*Decision:* TBD
