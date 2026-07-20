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

  function confirmDelete(imageIndex: number) {
    // react-native-image-viewing tracks its own currentImageIndex and doesn't
    // reset it when `images` shrinks (the component isn't remounted while
    // visible), so the index handed to the header can point past the end of the
    // array — e.g. after swiping then deleting down to one photo. The list
    // still displays the last valid image, so clamp to match what's on screen.
    const image = images[Math.min(imageIndex, images.length - 1)];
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
