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
    // react-native-image-viewing keeps its own paging index and does not
    // reconcile it when `images` shrinks under it (remounting it mid-view — by
    // changing its key or imageIndex — leaves its Modal blank, so we can't force
    // a resync). After deleting the photo you were on, its index therefore
    // points one past the new end, and the pager falls back to displaying the
    // last remaining photo. Clamp to that same last index so a delete always
    // targets the photo actually on screen — including deleting several in a
    // row. `initialIndex`/`viewerIndex` must stay fixed while open (see the
    // callers) so the pager is never remounted out from under this.
    const index = Math.min(Math.max(reportedIndex, 0), images.length - 1);
    const image = images[index];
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
