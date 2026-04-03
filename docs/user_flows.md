# Reclaim — User Flows

> These flows describe the step-by-step paths users take through the app for each core action. Steps marked with `[?]` depend on open questions or TBD fields.

---

## 1. Authentication

**Actor:** Any user

1. Open app
2. Enter email + password
3. Tap "Sign In"
4. Land on Jobs list (home screen)

---

## 2. Create a Job

**Actor:** Any user

1. From Jobs list → tap "New Job"
2. Fill in job details `[? fields TBD — e.g. property address, client name, date]`
3. Tap "Create Job"
4. Land on Job detail screen (empty — no tasks or documents yet)

---

## 3. Add a Task to a Job

**Actor:** Field Tech (on-site)

1. From Job detail → tap "Add Task"
2. Fill in task details `[? fields TBD — e.g. task type, description, location in property]`
3. Tap "Add Photo"
4. Camera opens → capture photo → preview
5. Confirm photo or retake
6. Optionally tap "Add Another Photo" and repeat
7. Tap "Save Task"
8. Return to Job detail — task appears in task list

---

## 4. Fill Out a Document

**Actor:** Field Tech (on-site)

1. From Job detail → tap "Add Document"
2. Select a document template from the list `[? what templates exist — see documents.md]`
3. Fill in form fields
4. Tap "Save Document"
5. Return to Job detail — document appears in document list

---

## 5. PM Sign-Off on a Task

**Actor:** Project Manager

1. From Job detail → tap a task to open Task detail
2. Review task details and photo evidence
3. Tap "Sign Off"
4. Confirmation prompt: "Sign off on [task name]?"
5. Confirm → task marked as signed off with PM name + timestamp
6. Return to Task detail — sign-off status visible

---

## 6. Generate Submission Packet

**Actor:** Any user

1. From Job detail → tap "Generate Packet"
2. Review summary: tasks included, documents included, sign-off status `[? do all tasks need to be signed off before generating?]`
3. Tap "Confirm & Generate"
4. Loading state while backend assembles PDF
5. Success screen — packet available to view or share `[? delivery mechanism TBD]`

---

## Open Questions Raised by These Flows

- What fields does a Job have at creation time?
- What fields does a Task have beyond photos?
- Does packet generation require all tasks to be signed off, or is it available at any point?
- Can a task be edited after sign-off, or does sign-off lock it?
- Can a document be edited after it's been saved?
