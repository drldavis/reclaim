# Plan: Task 14 — Add Room Screen + SelectItem Component

## Context
Task 9 scaffolded `app/(app)/jobs/[id]/rooms/new.tsx` as a placeholder. This task implements the Add Room screen — the most complex screen in the app. The user names a room, then taps "Add Item" to open a bottom sheet showing all 83 catalog items. Items can be toggled on/off. When the user taps "Confirm", the app:
1. Patches the job to append the new room
2. Creates one line item per selected item (with an empty initial quantity)
3. Navigates back to Job Detail

This task also introduces `lib/catalogItems.ts`, the hardcoded item list, and the `SelectItemSheet` component.

---

## Step 1 — Catalog Items Constant (`lib/catalogItems.ts`)

Create `mobile/lib/catalogItems.ts`. This is a compile-time constant — never fetched from the API.

```ts
export type CatalogItem = {
  name: string;
  isJobLevel: boolean; // true for items 78–83
};

export const CATALOG_ITEMS: CatalogItem[] = [
  { name: 'Contents Manipulation', isJobLevel: false },
  { name: 'Water Extraction', isJobLevel: false },
  { name: 'Plastic Protection/Cover Contents - SF', isJobLevel: false },
  { name: 'Containment Plastic - SF', isJobLevel: false },
  { name: 'Zippers', isJobLevel: false },
  { name: 'Detach Door', isJobLevel: false },
  { name: 'Floor Protection', isJobLevel: false },
  { name: 'Block Furniture', isJobLevel: false },
  { name: 'Temporary Decon Chamber #', isJobLevel: false },
  { name: 'Refrigerator', isJobLevel: false },
  { name: 'Washing Machine', isJobLevel: false },
  { name: 'Dryer', isJobLevel: false },
  { name: 'Dishwasher', isJobLevel: false },
  { name: 'Stove', isJobLevel: false },
  { name: 'Garbage Disposal', isJobLevel: false },
  { name: 'Detach Water Softener or RO', isJobLevel: false },
  { name: 'Lift Carpet for Drying - SF', isJobLevel: false },
  { name: 'Tear Out Carpet - SF', isJobLevel: false },
  { name: 'Tear Out Carpet Pad - SF', isJobLevel: false },
  { name: 'Tear Out Tack Strip - LF', isJobLevel: false },
  { name: 'Tear Out Laminate/Floating Floor - SF', isJobLevel: false },
  { name: 'Tear Out Wood Floor - SF', isJobLevel: false },
  { name: 'Tear Out Tile - SF', isJobLevel: false },
  { name: 'Tear Out Vinyl - SF', isJobLevel: false },
  { name: 'Tear Out Subfloor', isJobLevel: false },
  { name: 'Tear Out Drywall up to 2\' High - LF', isJobLevel: false },
  { name: 'Tear Out Drywall up to 4\' High - LF', isJobLevel: false },
  { name: 'Tear Out Drywall - SF', isJobLevel: false },
  { name: 'Tear Out Plaster - SF', isJobLevel: false },
  { name: 'Tear Out Paneling/Plywood - SF', isJobLevel: false },
  { name: 'Tear Out Insulation', isJobLevel: false },
  { name: 'Baseboard - LF', isJobLevel: false },
  { name: 'Tear Out Trim / Door Casing - LF', isJobLevel: false },
  { name: 'Detach Upper Cabinets - LF', isJobLevel: false },
  { name: 'Detach Lower Cabinets - LF', isJobLevel: false },
  { name: 'Detach Full Height Cabinets - LF', isJobLevel: false },
  { name: 'Detach Lowers & Prop Countertops - LF', isJobLevel: false },
  { name: 'Detach Countertop - Granite/Solid Surface - SF', isJobLevel: false },
  { name: 'Detach Countertop - Tile - SF', isJobLevel: false },
  { name: 'Detach Countertop Laminate - LF', isJobLevel: false },
  { name: 'Detach Backsplash - LF', isJobLevel: false },
  { name: 'Tear Out Toe Kick - LF', isJobLevel: false },
  { name: 'Detach Vanity Lower Cab/Single Unit - LF', isJobLevel: false },
  { name: 'Detach Vanity Counter Top', isJobLevel: false },
  { name: 'Detach Sink - Single (remove from counter)', isJobLevel: false },
  { name: 'Detach Sink - Double (remove from counter)', isJobLevel: false },
  { name: 'Detach Sink - Pedestal', isJobLevel: false },
  { name: 'Tear Out Surround', isJobLevel: false },
  { name: 'Tear Out Surround - Fiberglass (1 Piece)', isJobLevel: false },
  { name: 'Tear Out Tile Shower (walls + floor) - SF', isJobLevel: false },
  { name: 'Tear Out Shower Pan - Fiberglass', isJobLevel: false },
  { name: 'Tear Out Shower Pan - Concrete - SF', isJobLevel: false },
  { name: 'Tear Out Tub', isJobLevel: false },
  { name: 'Shower Door(s)', isJobLevel: false },
  { name: 'Shower Enclosure (ex. Glass wall/half wall) - SF', isJobLevel: false },
  { name: 'Shower/Tub - Spout/Head/Handle', isJobLevel: false },
  { name: 'Detach Mirror - SF', isJobLevel: false },
  { name: 'Detach Supply Line', isJobLevel: false },
  { name: 'Detach P-Trap', isJobLevel: false },
  { name: 'Angle Stop - Cap/Replace', isJobLevel: false },
  { name: 'Cap Plumbing Line #', isJobLevel: false },
  { name: 'Toilet', isJobLevel: false },
  { name: 'Water Heater', isJobLevel: false },
  { name: 'Install Temp Sink', isJobLevel: false },
  { name: 'Temp Sink - Detach/Reset', isJobLevel: false },
  { name: 'HVAC', isJobLevel: false },
  { name: 'Mask Vents', isJobLevel: false },
  { name: 'Cat 1/2 Cleaning', isJobLevel: false },
  { name: 'HEPA Vacuuming - HR', isJobLevel: false },
  { name: 'Apply Antimicrobial - SF', isJobLevel: false },
  { name: 'Cat 3 Cleaning', isJobLevel: false },
  { name: 'HEPA Vacuuming - SF', isJobLevel: false },
  { name: 'Apply Antimicrobial - SF (Cat 3)', isJobLevel: false },
  { name: 'Clean/Sanitize Surface/Pre - SF', isJobLevel: false },
  { name: 'Clean/Sanitize Surface/Post - SF', isJobLevel: false },
  { name: 'Clean Studs Heavy - SF', isJobLevel: false },
  { name: 'Sealing/Encapsulation/Wire Brush', isJobLevel: false },
  // Job-level items (78–83): quantities stored under "job" sentinel key
  { name: 'PPE - Suit Per Job #', isJobLevel: true },
  { name: 'PPE - Respirator Per Job #', isJobLevel: true },
  { name: 'PPE - 2 Pack Cartridge #', isJobLevel: true },
  { name: 'Haul Debris - # Truck Loads', isJobLevel: true },
  { name: 'HEPA Vac Filter', isJobLevel: true },
  { name: 'Air Scrubber HEPA Filter', isJobLevel: true },
];
```

---

## Step 2 — SelectItemSheet Component (`components/SelectItemSheet.tsx`)

Create `mobile/components/SelectItemSheet.tsx`. This is a Modal-based bottom sheet (using React Native's built-in `Modal` — no third-party sheet library needed for MVP).

```tsx
import { useState } from 'react';
import {
  FlatList,
  Modal,
  SafeAreaView,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';
import { CATALOG_ITEMS } from '../lib/catalogItems';

type SelectItemSheetProps = {
  visible: boolean;
  selectedItems: string[];
  onToggle: (itemName: string) => void;
  onClose: () => void;
};

const ROOM_ITEMS = CATALOG_ITEMS.filter((i) => !i.isJobLevel);
const JOB_ITEMS = CATALOG_ITEMS.filter((i) => i.isJobLevel);

export function SelectItemSheet({
  visible,
  selectedItems,
  onToggle,
  onClose,
}: SelectItemSheetProps) {
  const [search, setSearch] = useState('');

  const selectedSet = new Set(selectedItems);

  const filteredRoom = search
    ? ROOM_ITEMS.filter((i) => i.name.toLowerCase().includes(search.toLowerCase()))
    : ROOM_ITEMS;

  const filteredJob = search
    ? JOB_ITEMS.filter((i) => i.name.toLowerCase().includes(search.toLowerCase()))
    : JOB_ITEMS;

  const sections = [
    ...(filteredRoom.length > 0
      ? [{ type: 'header' as const, label: 'Room Items' }, ...filteredRoom.map((i) => ({ type: 'item' as const, item: i }))]
      : []),
    ...(filteredJob.length > 0
      ? [{ type: 'header' as const, label: 'Job-Level Items' }, ...filteredJob.map((i) => ({ type: 'item' as const, item: i }))]
      : []),
  ];

  return (
    <Modal visible={visible} animationType="slide" presentationStyle="pageSheet">
      <SafeAreaView style={styles.container}>
        {/* Header */}
        <View style={styles.sheetHeader}>
          <Text style={styles.sheetTitle}>Select Items</Text>
          <TouchableOpacity onPress={onClose} style={styles.doneButton}>
            <Text style={styles.doneText}>Done</Text>
          </TouchableOpacity>
        </View>

        {/* Search */}
        <TextInput
          style={styles.searchInput}
          placeholder="Search items…"
          placeholderTextColor="#bbb"
          value={search}
          onChangeText={setSearch}
          autoCapitalize="none"
          clearButtonMode="while-editing"
        />

        {/* Item List */}
        <FlatList
          data={sections}
          keyExtractor={(row, i) =>
            row.type === 'header' ? `header-${i}` : row.item.name
          }
          renderItem={({ item: row }) => {
            if (row.type === 'header') {
              return <Text style={styles.groupHeader}>{row.label}</Text>;
            }
            const isSelected = selectedSet.has(row.item.name);
            return (
              <TouchableOpacity
                style={styles.itemRow}
                onPress={() => onToggle(row.item.name)}
                activeOpacity={0.7}
              >
                <Text style={styles.itemName}>{row.item.name}</Text>
                <View style={[styles.checkbox, isSelected && styles.checkboxSelected]}>
                  {isSelected && <Text style={styles.checkmark}>✓</Text>}
                </View>
              </TouchableOpacity>
            );
          }}
          keyboardShouldPersistTaps="handled"
        />
      </SafeAreaView>
    </Modal>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#fff' },
  sheetHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    padding: 16,
    borderBottomWidth: 1,
    borderColor: '#eee',
  },
  sheetTitle: { fontSize: 17, fontWeight: '600' },
  doneButton: { padding: 4 },
  doneText: { fontSize: 16, color: '#2563EB', fontWeight: '600' },
  searchInput: {
    margin: 12,
    borderWidth: 1,
    borderColor: '#ddd',
    borderRadius: 8,
    padding: 10,
    fontSize: 15,
    backgroundColor: '#f5f5f5',
  },
  groupHeader: {
    fontSize: 12,
    fontWeight: '600',
    color: '#888',
    textTransform: 'uppercase',
    letterSpacing: 0.5,
    paddingHorizontal: 16,
    paddingTop: 12,
    paddingBottom: 6,
    backgroundColor: '#f9fafb',
  },
  itemRow: {
    flexDirection: 'row',
    alignItems: 'center',
    padding: 14,
    paddingHorizontal: 16,
    borderBottomWidth: 1,
    borderColor: '#f0f0f0',
  },
  itemName: { flex: 1, fontSize: 15, color: '#111' },
  checkbox: {
    width: 22,
    height: 22,
    borderRadius: 4,
    borderWidth: 2,
    borderColor: '#ccc',
    alignItems: 'center',
    justifyContent: 'center',
    marginLeft: 8,
  },
  checkboxSelected: { borderColor: '#2563EB', backgroundColor: '#2563EB' },
  checkmark: { color: '#fff', fontSize: 13, fontWeight: '700' },
});
```

---

## Step 3 — Add Room Screen (`app/(app)/jobs/[id]/rooms/new.tsx`)

```tsx
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import {
  ActivityIndicator,
  Alert,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';
import { useQueryClient } from '@tanstack/react-query';
import { SelectItemSheet } from '../../../../components/SelectItemSheet';
import { CATALOG_ITEMS } from '../../../../lib/catalogItems';
import { useApiClient } from '../../../../lib/api';

type NewRoomFormValues = {
  roomName: string;
};

export default function NewRoomScreen() {
  const { id: jobId } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const api = useApiClient();
  const queryClient = useQueryClient();

  const [selectedItems, setSelectedItems] = useState<string[]>([]);
  const [sheetVisible, setSheetVisible] = useState(false);
  const [saving, setSaving] = useState(false);

  const { control, handleSubmit, formState: { errors } } = useForm<NewRoomFormValues>({
    defaultValues: { roomName: '' },
  });

  function toggleItem(itemName: string) {
    setSelectedItems((prev) =>
      prev.includes(itemName)
        ? prev.filter((n) => n !== itemName)
        : [...prev, itemName]
    );
  }

  async function onConfirm(values: NewRoomFormValues) {
    if (!values.roomName.trim()) return;

    setSaving(true);
    try {
      // 1. Append room to job — API returns the updated job with the new room's UUID.
      const updatedJob = await api.patch<{ rooms: { id: string; name: string }[] }>(
        `/jobs/${jobId}`,
        { room: { name: values.roomName.trim() } }
      );

      // Find the newly appended room (last in the array).
      const newRoom = updatedJob.rooms[updatedJob.rooms.length - 1];

      // 2. Create one line item per selected item.
      const itemCreations = selectedItems.map((itemName) => {
        const catalogItem = CATALOG_ITEMS.find((i) => i.name === itemName);
        const quantityKey = catalogItem?.isJobLevel ? 'job' : newRoom.id;
        return api.post(`/jobs/${jobId}/line-items`, {
          item_name: itemName,
          quantities: { [quantityKey]: '' },
        });
      });

      await Promise.all(itemCreations);

      // 3. Invalidate caches so Job Detail reflects the new room and item counts.
      await queryClient.invalidateQueries({ queryKey: ['jobs', jobId] });

      router.back();
    } catch (err: any) {
      Alert.alert('Failed to save room', err.message ?? 'Unknown error');
    } finally {
      setSaving(false);
    }
  }

  return (
    <View style={styles.container}>
      {/* Room Name */}
      <View style={styles.section}>
        <Text style={styles.label}>Room Name</Text>
        <Controller
          control={control}
          name="roomName"
          rules={{ required: 'Room name is required' }}
          render={({ field: { value, onChange, onBlur } }) => (
            <TextInput
              style={[styles.input, errors.roomName && styles.inputError]}
              value={value}
              onChangeText={onChange}
              onBlur={onBlur}
              placeholder="e.g. Kitchen, Master Bath"
              placeholderTextColor="#bbb"
              autoFocus
            />
          )}
        />
        {errors.roomName ? (
          <Text style={styles.errorText}>{errors.roomName.message}</Text>
        ) : null}
      </View>

      {/* Selected Items Summary */}
      <View style={styles.section}>
        <Text style={styles.label}>Items</Text>
        {selectedItems.length === 0 ? (
          <Text style={styles.noItems}>No items selected</Text>
        ) : (
          selectedItems.map((name) => (
            <Text key={name} style={styles.selectedItem}>• {name}</Text>
          ))
        )}
        <TouchableOpacity style={styles.addItemButton} onPress={() => setSheetVisible(true)}>
          <Text style={styles.addItemText}>+ Add Item</Text>
        </TouchableOpacity>
      </View>

      {/* Confirm / Back */}
      <View style={styles.actions}>
        <TouchableOpacity
          style={[styles.confirmButton, saving && styles.buttonDisabled]}
          onPress={handleSubmit(onConfirm)}
          disabled={saving}
        >
          {saving ? (
            <ActivityIndicator color="#fff" />
          ) : (
            <Text style={styles.confirmText}>Confirm</Text>
          )}
        </TouchableOpacity>
        <TouchableOpacity style={styles.cancelButton} onPress={() => router.back()}>
          <Text style={styles.cancelText}>Cancel</Text>
        </TouchableOpacity>
      </View>

      <SelectItemSheet
        visible={sheetVisible}
        selectedItems={selectedItems}
        onToggle={toggleItem}
        onClose={() => setSheetVisible(false)}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#fff', padding: 16 },
  section: { marginBottom: 24 },
  label: { fontSize: 13, fontWeight: '600', color: '#444', marginBottom: 8 },
  input: {
    borderWidth: 1,
    borderColor: '#ddd',
    borderRadius: 8,
    padding: 12,
    fontSize: 16,
    color: '#111',
    backgroundColor: '#fafafa',
  },
  inputError: { borderColor: '#c00' },
  errorText: { color: '#c00', fontSize: 12, marginTop: 4 },
  noItems: { color: '#aaa', fontSize: 14, marginBottom: 8 },
  selectedItem: { fontSize: 14, color: '#333', marginBottom: 4 },
  addItemButton: { marginTop: 10 },
  addItemText: { fontSize: 15, color: '#2563EB', fontWeight: '600' },
  actions: { marginTop: 'auto', gap: 8 },
  confirmButton: {
    backgroundColor: '#2563EB',
    borderRadius: 10,
    padding: 16,
    alignItems: 'center',
  },
  buttonDisabled: { backgroundColor: '#93c5fd' },
  confirmText: { color: '#fff', fontSize: 16, fontWeight: '600' },
  cancelButton: { alignItems: 'center', padding: 12 },
  cancelText: { color: '#888', fontSize: 16 },
});
```

---

## Notes

- **Parallel line item creation:** `Promise.all` fires all `POST /jobs/:id/line-items` requests concurrently. With up to 83 items this is fine — if the backend ever throttles, switch to sequential.
- **Job-level items:** Items with `isJobLevel: true` use the `"job"` sentinel key instead of the room UUID. The `SelectItemSheet` exposes this via `CatalogItem.isJobLevel`; the save logic in the screen reads it.
- **No Zustand for selection state:** Selected items are local component state — they're discarded on back navigation (no confirm = no write).
- **Room UUID:** The room's UUID is generated server-side by the Go `AppendRoom` handler. The client reads the last element of the returned `rooms` array to get it.
- **`gap` style:** Requires React Native 0.71+. If the project targets an older RN version, replace with `marginBottom` on each action button.

---

## Verification

- [ ] Screen renders without TypeScript errors
- [ ] Room name field is required — tapping Confirm with an empty name shows a validation error
- [ ] Tapping "Add Item" opens the SelectItemSheet
- [ ] Items can be toggled on and off in the sheet
- [ ] Search in the sheet filters both room-level and job-level sections
- [ ] Tapping Done closes the sheet; selected items are listed on the screen
- [ ] Tapping Confirm with a room name and selected items: appends the room to the job, creates the correct number of line items, and navigates back to Job Detail
- [ ] Job-level items (PPE, haul debris) are created with `quantities: {"job": ""}` (verify in DB or API)
- [ ] Room-level items are created with `quantities: {<roomId>: ""}` (verify in DB or API)
- [ ] Job Detail screen shows the new room with correct item count after returning
- [ ] Tapping Cancel navigates back with no writes
- [ ] Saving with 0 selected items creates the room but no line items
