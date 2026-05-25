# Reclaim — User Flows

> These flows describe the step-by-step paths users take through the app for each core action. Steps marked with `[?]` depend on open questions or TBD fields.

---

## Overview

```mermaid
flowchart LR
  A(Login View) --> B(Jobs View)
  B --Create Job--> C(Create Job View)
  C -.-> D[Enter Job Details]
  C --Submit--> E(Job Detail View)
  E --Add Room--> F(New Room View)
  F -.-> G[Name Room]
  F --Add Item--> H(Select Item Sheet)
  H --> F
  F --Confirm--> E
  E --> B
```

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

1. From Jobs list → tap "Create Job"
2. Land on Create Job View
3. Enter job details (insured first and last name, property address, date of loss, insurance info, adjuster info)
4. Tap "Create" → job is saved → land on Job Detail View
5. Add rooms (repeatable):
   - Tap "Add Room" → New Room View opens
   - Name the room (e.g. "Kitchen", "Master Bath")
   - Add items (repeatable): tap "Add Item" → Select Item sheet opens → pick item → sheet closes
   - Tap "Confirm" → room and its items are saved → return to Job Detail View
6. Repeat step 5 for each room
7. Return to Jobs list when done

> Rooms can be added to any existing job at any time — this flow is the same whether setting up a new job or returning to add rooms later.

---

## 3. Edit Item Quantity

**Actor:** Any user

```mermaid
flowchart LR
  A(Jobs View) --> B(Job Detail View)
  B --> C(Room View)
  C -.-> D[Edit Item Quantity]
  C -.-> E[Edit Item Quantity]
  C -.-> F[Edit Item Quantity]
  B --> G(Room View)
  G -.-> H[Edit Item Quantity]
  G -.-> I[Edit Item Quantity]
  G -.-> J[Edit Item Quantity]
  B --> A
  C --> B
  G --> B
```

1. From Jobs list → tap a job → Job detail view
2. Tap a room → Room view (lists items and current quantities)
3. Tap the quantity field on an item → field becomes editable inline
4. Enter new quantity
5. Tap away or confirm → quantity saves automatically

