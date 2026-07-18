import { Stack, useLocalSearchParams, useRouter } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, Alert, Pressable, ScrollView, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";
import { CameraCaptureModal } from "../../../../../components/CameraCaptureModal";
import { LineItemSheet } from "../../../../../components/LineItemSheet";
import { PhotoGrid } from "../../../../../components/PhotoGrid";
import { PhotoViewer } from "../../../../../components/PhotoViewer";
import { useRoomView, type RoomViewItem } from "../../../../../lib/hooks/useRoomView";
import {
  useRoomImages,
  type UploadAsset,
} from "../../../../../lib/hooks/useRoomImages";
import { useTheme } from "../../../../../lib/theme-context";
import {
  ROOM_ITEMS,
  findCatalogItem,
  unitForValue,
} from "../../../../../lib/catalogItems";
import { SelectItemSheet } from "../../../../../components/SelectItemSheet";
import { FAB } from "../../../../../components/ui/fab";
import {
  BackButton,
  EmptyState,
  ListCard,
  ListItem,
  Separator,
  Text,
} from "../../../../../components/ui";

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

  const { images, pending, uploadImage, retry, deleteImage } = useRoomImages(
    jobId ?? "",
    roomId ?? "",
  );

  const [sheetVisible, setSheetVisible] = useState(false);
  const [sheetItem, setSheetItem] = useState<RoomViewItem | null>(null);
  const [viewerIndex, setViewerIndex] = useState<number | null>(null);
  const [cameraVisible, setCameraVisible] = useState(false);

  function handleDeleteRoom() {
    Alert.alert("Delete Room", `Remove "${roomName}" and all its items?`, [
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
    ]);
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
      for (const asset of result.assets) {
        uploadImage(await toJpegAsset(asset));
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

  // Same stay-open-on-delete behavior as CameraCaptureModal's review viewer:
  // the list shifts the next photo into the current position, the index clamps
  // when the last photo is deleted, and the viewer only closes when none
  // remain. On failure the viewer stays put (error surfaces via the global
  // mutation error handler).
  async function handleDeleteImage(imageId: string) {
    const remaining = images.length - 1;
    try {
      await deleteImage(imageId);
      if (remaining <= 0) {
        setViewerIndex(null);
      } else {
        setViewerIndex((prev) =>
          prev === null ? null : Math.min(prev, remaining - 1),
        );
      }
    } catch {
      // Failures are surfaced by the global mutation error handler.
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
          headerLeft: () => <BackButton to={`/jobs/${jobId}`} label="Job" />,
          headerRight: () => (
            <View style={{ flexDirection: "row" }}>
              <Pressable
                onPress={() => setCameraVisible(true)}
                accessibilityLabel="Take Photo"
                style={{ paddingHorizontal: 8, paddingVertical: 4 }}
              >
                <Ionicons
                  name="camera-outline"
                  size={20}
                  color={colors.foreground}
                />
              </Pressable>
              <Pressable
                onPress={handleDeleteRoom}
                accessibilityLabel="Delete Room"
                style={{ paddingHorizontal: 8, paddingVertical: 4 }}
              >
                <Ionicons
                  name="trash-outline"
                  size={20}
                  color={colors.foreground}
                />
              </Pressable>
            </View>
          ),
        }}
      />

      <ScrollView contentContainerStyle={{ flexGrow: 1, paddingBottom: 100 }}>
        {/* Line items */}
        {items.length === 0 ? (
          <View className="flex-1 items-center justify-center">
            <EmptyState
              title="No items"
              subtitle="No items added to this room."
            />
          </View>
        ) : (
          <View className="px-4 pt-2">
            <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
              Line Items
            </Text>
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
          </View>
        )}

        {/* Photos */}
        <View className="px-4 pt-6">
          <Text className="text-micro font-semibold text-hint uppercase tracking-widest mb-2">
            Photos
          </Text>
          <PhotoGrid
            images={images}
            pending={pending}
            onAdd={handleAddPhoto}
            onPressImage={(index) => setViewerIndex(index)}
            onRetry={retry}
          />
        </View>
      </ScrollView>

      <FAB label="Add Items" onPress={() => setSheetVisible(true)} />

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
            uploadImage({ uri: shot.uri, mimeType: "image/jpeg" });
          }
        }}
      />

      <PhotoViewer
        images={images}
        initialIndex={viewerIndex ?? 0}
        visible={viewerIndex !== null}
        onClose={() => setViewerIndex(null)}
        onDelete={(imageId) => void handleDeleteImage(imageId)}
      />
    </View>
  );
}
