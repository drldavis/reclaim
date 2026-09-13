import { Stack, useLocalSearchParams, useRouter } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, Alert, Pressable, ScrollView, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";
import { CameraCaptureModal } from "../../../../../../components/CameraCaptureModal";
import { LineItemSheet } from "../../../../../../components/LineItemSheet";
import { PhotoGrid } from "../../../../../../components/PhotoGrid";
import { PhotoViewer } from "../../../../../../components/PhotoViewer";
import { useRoomView, type RoomViewItem } from "../../../../../../lib/hooks/useRoomView";
import {
  useRoomPhotos,
  type UploadAsset,
} from "../../../../../../lib/hooks/useRoomPhotos";
import { useMoistureReadings } from "../../../../../../lib/hooks/useMoistureReadings";
import type { ImageRecord } from "../../../../../../lib/imageApi";
import { formatShortDate } from "../../../../../../lib/dates";
import { useTheme } from "../../../../../../lib/theme-context";
import {
  ROOM_ITEMS,
  findCatalogItem,
  unitForValue,
} from "../../../../../../lib/catalogItems";
import { SelectItemSheet } from "../../../../../../components/SelectItemSheet";
import {
  BackButton,
  Button,
  ListCard,
  ListItem,
  Separator,
  Text,
} from "../../../../../../components/ui";

const PICKER_OPTIONS = {
  mediaTypes: ["images"],
} satisfies ImagePicker.ImagePickerOptions;

// Library picks return the original file — the picker's `quality` re-encode
// only applies to camera captures, so on real devices this is usually an
// uncompressed HEIC the API would reject. Transcode to JPEG at the same 0.7
// compression the camera path uses. On failure, fall back to the original so
// the server's validation error surfaces in the failed tile instead of the
// photo silently disappearing.
async function toJpegAsset(
  asset: ImagePicker.ImagePickerAsset,
): Promise<UploadAsset> {
  try {
    const image = await ImageManipulator.manipulate(asset.uri).renderAsync();
    const result = await image.saveAsync({
      format: SaveFormat.JPEG,
      compress: 0.7,
    });
    return { uri: result.uri, mimeType: "image/jpeg" };
  } catch {
    return { uri: asset.uri, mimeType: asset.mimeType ?? "image/jpeg" };
  }
}

export default function RoomViewScreen() {
  const params = useLocalSearchParams<{ id: string; roomId: string }>();
  const jobId = Array.isArray(params.id) ? params.id[0] : params.id;
  const roomId = Array.isArray(params.roomId)
    ? params.roomId[0]
    : params.roomId;
  const router = useRouter();
  const colors = useTheme();

  const {
    roomName,
    items,
    selectedItemNames,
    isLoading,
    error,
    saveValue,
    addItem,
    removeItem,
    deleteRoom,
  } = useRoomView(jobId ?? "", roomId ?? "");

  const {
    photoGroups,
    viewerImageRecords,
    photoCount,
    addPhoto,
    retryPhotoUpload,
    discardFailedUpload,
    deletePhoto,
  } = useRoomPhotos(jobId ?? "", roomId ?? "");
  const moistureReadings = useMoistureReadings(jobId ?? "", roomId ?? "");

  let moistureReadingsSubtitle = "0 days · No readings yet";
  if (moistureReadings.isLoading && !moistureReadings.data) {
    moistureReadingsSubtitle = "Loading…";
  } else if (!moistureReadings.data) {
    moistureReadingsSubtitle = "Could not load";
  } else if (moistureReadings.data.latest_logged_date) {
    const dayLabel = moistureReadings.data.day_count === 1 ? "day" : "days";
    const latestDate = formatShortDate(moistureReadings.data.latest_logged_date);
    moistureReadingsSubtitle = `${moistureReadings.data.day_count} ${dayLabel} · Latest ${latestDate}`;
  }

  const [sheetVisible, setSheetVisible] = useState(false);
  const [sheetItem, setSheetItem] = useState<RoomViewItem | null>(null);
  // The open viewer pages through a snapshot of the records taken when it was
  // opened, not the live list. The pager addresses photos by position and never
  // re-checks, while the live list is newest-day-first — so an upload confirming
  // in the background inserts ahead of older days and would silently change the
  // photo on screen. Deletes still shrink the snapshot, which is what the pager
  // already handles (see PhotoViewer).
  const [openViewer, setOpenViewer] = useState<{
    records: ImageRecord[];
    index: number;
  } | null>(null);
  const [cameraVisible, setCameraVisible] = useState(false);

  function handleDeleteRoom() {
    Alert.alert(
      "Delete Room",
      `Permanently delete "${roomName}"? ${items.length} line item${items.length === 1 ? "" : "s"} and ${photoCount} photo${photoCount === 1 ? "" : "s"} will be deleted. This cannot be undone.`,
      [
        { text: "Cancel", style: "cancel" },
        {
          text: "Delete",
          style: "destructive",
          onPress: async () => {
            try {
              await deleteRoom();
              router.back();
            } catch {
              // deleteRoom is a TanStack mutation — failures are surfaced and
              // logged by the global mutation error handler. Swallow here so we
              // stay on the screen instead of navigating back.
            }
          },
        },
      ],
    );
  }

  async function chooseFromLibrary() {
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      Alert.alert(
        "Photo Library Access Needed",
        "Enable photo library access for Reclaim in Settings to add photos.",
      );
      return;
    }
    const result = await ImagePicker.launchImageLibraryAsync({
      ...PICKER_OPTIONS,
      allowsMultipleSelection: true,
    });
    if (!result.canceled) {
      // Not awaited: the picked asset renders the tile straight away, and the
      // JPEG transcode each upload needs happens behind it.
      for (const asset of result.assets) {
        addPhoto(asset.uri, () => toJpegAsset(asset));
      }
    }
  }

  function handleAddPhoto() {
    Alert.alert("Add Photo", undefined, [
      {
        text: "Take Photo",
        onPress: () => setCameraVisible(true),
      },
      { text: "Choose from Library", onPress: () => void chooseFromLibrary() },
      { text: "Cancel", style: "cancel" },
    ]);
  }

  function handleOpenPhoto(imageRecordId: string) {
    const selectedViewerIndex = viewerImageRecords.findIndex(
      (imageRecord) => imageRecord.id === imageRecordId,
    );
    if (selectedViewerIndex !== -1) {
      setOpenViewer({ records: viewerImageRecords, index: selectedViewerIndex });
    }
  }

  // Drop the photo from the snapshot immediately, before the request settles:
  // the delete round-trip includes a synchronous object-storage delete, and
  // waiting on it is exactly what felt slow (see useRoomPhotos). Emptying the
  // snapshot closes the viewer in the same commit, so it never renders an empty
  // pager. Computed functionally so two quick deletes can't both act on the same
  // pre-render snapshot and leave the viewer open over zero photos.
  async function handleDeletePhoto(imageId: string) {
    const snapshotBeforeDelete = openViewer;
    setOpenViewer((current) => {
      if (!current) return null;
      const remaining = current.records.filter(
        (imageRecord) => imageRecord.id !== imageId,
      );
      return remaining.length === 0 ? null : { ...current, records: remaining };
    });
    try {
      await deletePhoto(imageId);
    } catch {
      // The grid restores the photo through the mutation's onError; put the
      // viewer back too so the two never disagree. The alert itself comes from
      // the global mutation error handler.
      setOpenViewer(snapshotBeforeDelete);
    }
  }

  if (isLoading) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <ActivityIndicator />
      </View>
    );
  }

  if (error) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <Text className="text-destructive text-center p-6">
          {error.message}
        </Text>
      </View>
    );
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen
        options={{
          title: roomName ?? "Room",
          headerLeft: () => (
            <BackButton fallbackHref={`/jobs/${jobId}`} label="Job" />
          ),
          headerRight: () => (
            <Pressable
              onPress={handleDeleteRoom}
              accessibilityLabel="Delete Room"
              style={{ width: 44, height: 44, alignItems: "center", justifyContent: "center" }}
            >
              <Ionicons
                name="trash-outline"
                size={20}
                color={colors.foreground}
              />
            </Pressable>
          ),
        }}
      />

      <ScrollView contentContainerStyle={{ paddingBottom: 40 }}>
        {/* MOISTURE READINGS */}
        <View className="px-4 pt-4">
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
            Moisture Readings
          </Text>
          <ListCard>
            <ListItem
              title="Moisture Readings"
              subtitle={moistureReadingsSubtitle}
              onPress={() =>
                router.push(`/jobs/${jobId}/rooms/${roomId}/moisture-readings`)
              }
              accessibilityLabel={`Open Moisture Readings. ${moistureReadingsSubtitle}`}
              className="bg-card"
            />
          </ListCard>
          {moistureReadings.error ? (
            <Button
              variant="ghost"
              size="sm"
              className="self-start mt-1"
              onPress={() => void moistureReadings.refetch()}
              accessibilityLabel="Retry moisture readings"
            >
              Try Again
            </Button>
          ) : null}
        </View>

        {/* LINE ITEMS */}
        <View className="px-4 pt-4">
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
            Line Items
          </Text>
          {items.length > 0 && (
            <ListCard>
              {items.map((item, index) => {
                const catalogItem = findCatalogItem(item.itemName);
                const unit = catalogItem
                  ? unitForValue(catalogItem, item.value.selections)
                  : null;
                return (
                  <View key={item.lineItemId}>
                    {index > 0 && <Separator />}
                    <ListItem
                      title={item.itemName}
                      onPress={() => setSheetItem(item)}
                      trailing={
                        <Text className="text-footnote text-muted-foreground">
                          {item.value.count
                            ? `${item.value.count}${unit ? ` ${unit}` : ""}`
                            : "—"}
                        </Text>
                      }
                      className="bg-card"
                    />
                  </View>
                );
              })}
            </ListCard>
          )}
          <View className="py-3">
            <Button
              variant="outline"
              size="sm"
              className="self-start"
              onPress={() => setSheetVisible(true)}
            >
              + Add Items
            </Button>
          </View>
        </View>

        {/* PHOTOS */}
        <View className="px-4 pt-4">
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
            Photos
          </Text>
          <PhotoGrid
            groups={photoGroups}
            onAdd={handleAddPhoto}
            onOpenPhoto={handleOpenPhoto}
            onRetryUpload={retryPhotoUpload}
            onDiscardUpload={(localPhotoId) => void discardFailedUpload(localPhotoId)}
          />
        </View>
      </ScrollView>

      <SelectItemSheet
        visible={sheetVisible}
        title="Room Items"
        items={ROOM_ITEMS.filter(
          (item) => !selectedItemNames.includes(item.name),
        )}
        selectedItems={[]}
        onConfirm={async (names) => {
          await Promise.all(names.map((name) => addItem(name)));
        }}
        onClose={() => setSheetVisible(false)}
      />

      <LineItemSheet
        visible={sheetItem !== null}
        item={sheetItem}
        catalogItem={sheetItem ? findCatalogItem(sheetItem.itemName) : null}
        onSave={saveValue}
        onDelete={removeItem}
        onClose={() => setSheetItem(null)}
      />

      <CameraCaptureModal
        visible={cameraVisible}
        onClose={() => setCameraVisible(false)}
        onDone={(shots) => {
          for (const shot of shots) {
            // Camera captures are already JPEG, so there is nothing to prepare.
            addPhoto(shot.uri, async () => ({
              uri: shot.uri,
              mimeType: "image/jpeg",
            }));
          }
        }}
      />

      <PhotoViewer
        images={openViewer?.records ?? []}
        initialIndex={openViewer?.index ?? 0}
        visible={openViewer !== null}
        onClose={() => setOpenViewer(null)}
        onDelete={(imageId) => void handleDeletePhoto(imageId)}
      />
    </View>
  );
}
