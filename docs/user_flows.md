# Reclaim — User Flows

> These flows describe the step-by-step paths users take through the app for each core action. Steps marked with `[?]` depend on open questions or TBD fields.

---

## Overview

```mermaid
flowchart LR
  A(Login View) --> B(Jobs View)
  B --Create Job-->C(Create Job View)
  C -.-> D[Enter Job Details]
  C -- Add Room --> E(New Room View)
  E -- Add Item --> F(Select Item Component)
  E -- Add Item --> H(Select Item Component)
  E -- Add Item --> I(Select Item Component)
  C -- Add Room --> G(New Room View)
  G -- Add Item --> J(Select Item Component)
  G -- Add Item --> K(Select Item Component)
  G -- Add Item --> L(Select Item Component)
  C --> B
  E --> C
  G --> C
  F --> E
  H --> E
  I --> E
  J --> G
  K --> G
  L --> G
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
3. Enter job details `[? fields TBD — e.g. property address, client name, date]`
4. Add rooms (repeatable):
   - Tap "Add Room" → New Room View opens
   - Add items to the room (repeatable): tap "Add Item" → Select Item Component
5. Tap "Create" (or equivalent confirm action)
6. Return to Jobs list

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

