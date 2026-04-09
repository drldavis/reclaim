# Document Descriptions

---

## Rooms & Line Items

Line items track demolition and removal work performed at a job, organized by room.

- **Rooms**: Added to a job during creation. Each room has a name (e.g., "Kitchen", "Master Bath"). Stored as a JSONB array on the `jobs` record.
- **Item picker (Select Item Component)**: A pre-defined list of demolition/removal items (83 total) presented to the tech when adding items to a room. The selected item's name is stored as `item_name` on the `line_items` record.
- **Quantities**: Entered inline per room. Stored in a JSONB map on `line_items.quantities` keyed by room ID (e.g., `{"room-uuid-1": "24 SF"}`). Job-level items (PPE, haul debris, etc.) use the sentinel key `"job"` instead of a room ID.

Quantities can be edited at any time from the Room view.
