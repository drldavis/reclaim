import { Ionicons } from '@expo/vector-icons';
import { Alert, Pressable, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import ImageViewing from 'react-native-image-viewing';

type PhotoViewerProps = {
  images: { id: string; url: string }[];
  initialIndex: number;
  visible: boolean;
  onClose: () => void;
  onDelete: (imageId: string) => void;
};

// Full-screen photo viewer with pinch-zoom and swipe paging. Known accepted
// limitation: react-native-image-viewing uses core Image internally, so
// full-size views may re-download despite the thumbnail cache.
export function PhotoViewer({ images, initialIndex, visible, onClose, onDelete }: PhotoViewerProps) {
  const insets = useSafeAreaInsets();

  function confirmDelete(reportedIndex: number) {
    // `reportedIndex` is react-native-image-viewing's own paging index. Every
    // swipe re-derives it from the scroll position, so it normally matches the
    // photo on screen and no clamping is needed. The library does NOT update it
    // when `images` shrinks, though — so in the gap between a delete and the
    // next swipe it can still point one past the new end (deleting the last
    // photo, or deleting several in a row with no swipe between). There the
    // pager falls back to showing the last remaining photo, so clamp to that
    // index; the next swipe re-syncs and makes this a no-op. (We can't force a
    // resync ourselves — remounting the pager mid-view via its key or
    // imageIndex blanks its Modal, which is why the callers keep viewerIndex
    // fixed while the viewer is open.)
    const image = images[Math.min(reportedIndex, images.length - 1)];
    if (!image) return;
    Alert.alert('Delete Photo', 'Remove this photo from the room?', [
      { text: 'Cancel', style: 'cancel' },
      {
        text: 'Delete',
        style: 'destructive',
        onPress: () => onDelete(image.id),
      },
    ]);
  }

  return (
    <ImageViewing
      images={images.map((img) => ({ uri: img.url }))}
      imageIndex={initialIndex}
      visible={visible}
      onRequestClose={onClose}
      HeaderComponent={({ imageIndex }) => (
        <View
          style={{ paddingTop: insets.top }}
          className="flex-row items-center justify-between px-4 pb-2"
        >
          <Pressable
            onPress={onClose}
            accessibilityLabel="Close"
            style={{ paddingHorizontal: 8, paddingVertical: 8 }}
          >
            <Ionicons name="close" size={26} color="#FFFFFF" />
          </Pressable>
          <Pressable
            onPress={() => confirmDelete(imageIndex)}
            accessibilityLabel="Delete Photo"
            style={{ paddingHorizontal: 8, paddingVertical: 8 }}
          >
            <Ionicons name="trash-outline" size={24} color="#FFFFFF" />
          </Pressable>
        </View>
      )}
    />
  );
}
