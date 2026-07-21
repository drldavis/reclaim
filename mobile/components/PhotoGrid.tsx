import { Ionicons } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { useState } from 'react';
import { ActivityIndicator, Pressable, StyleSheet, View } from 'react-native';
import { cn } from '../lib/cn';
import { useTheme } from '../lib/theme-context';
import type { ImageRecord, PendingUpload } from '../lib/hooks/useRoomImages';

type PhotoGridProps = {
  images: ImageRecord[];
  pending: PendingUpload[];
  onAdd: () => void;
  onPressImage: (index: number) => void;
  onRetry: (localId: string) => void;
  className?: string;
};

function Tile({ children, className }: { children: React.ReactNode; className?: string }) {
  return (
    <View className="w-1/3 p-1">
      <View className={cn('aspect-square rounded-xl overflow-hidden', className)}>{children}</View>
    </View>
  );
}

type PhotoTileProps = {
  image?: ImageRecord;
  imageIndex?: number;
  pending?: PendingUpload;
  onPressImage: (index: number) => void;
  onRetry: (localId: string) => void;
};

type GridPhotoTile = {
  key: string;
  image?: ImageRecord;
  imageIndex?: number;
  pending?: PendingUpload;
};

function PhotoTile({ image, imageIndex, pending, onPressImage, onRetry }: PhotoTileProps) {
  const colors = useTheme();
  const localUri = pending?.uri ?? image?.previewUri;
  const [remoteDisplayed, setRemoteDisplayed] = useState(!localUri);
  const isFailed = pending?.status === 'failed';

  return (
    <Tile>
      <Pressable
        onPress={
          image && imageIndex !== undefined
            ? () => onPressImage(imageIndex)
            : isFailed
              ? () => onRetry(pending.localId)
              : undefined
        }
        accessibilityLabel={isFailed ? 'Retry Upload' : undefined}
        className="flex-1"
      >
        {image ? (
          <Image
            key="remote"
            source={{ uri: image.url, cacheKey: image.id }}
            style={StyleSheet.absoluteFill}
            contentFit="cover"
            transition={100}
            onDisplay={() => setRemoteDisplayed(true)}
          />
        ) : null}

        {localUri && !remoteDisplayed ? (
          <Image
            key="local"
            source={{ uri: localUri }}
            style={StyleSheet.absoluteFill}
            contentFit="cover"
          />
        ) : null}

        {pending?.status === 'uploading' ? (
          <View className="absolute inset-0 items-center justify-center bg-background/60">
            <ActivityIndicator color={colors.foreground} />
          </View>
        ) : null}

        {isFailed ? (
          <View className="absolute inset-0 items-center justify-center gap-1 bg-background/70">
            <Ionicons name="refresh-circle-outline" size={28} color={colors.destructive} />
          </View>
        ) : null}
      </Pressable>
    </Tile>
  );
}

export function PhotoGrid({
  images,
  pending,
  onAdd,
  onPressImage,
  onRetry,
  className,
}: PhotoGridProps) {
  const colors = useTheme();
  const completedImageIds = new Set(images.map((image) => image.id));
  const photoTiles: GridPhotoTile[] = [
    ...images.map((image, imageIndex) => ({
      key: image.renderKey ?? image.id,
      image,
      imageIndex,
    })),
    ...pending
      .filter((upload) => !upload.imageId || !completedImageIds.has(upload.imageId))
      .map((upload) => ({ key: upload.localId, pending: upload })),
  ];

  return (
    <View className={cn('flex-row flex-wrap -m-1', className)}>
      <Tile>
        <Pressable
          onPress={onAdd}
          accessibilityLabel="Add Photo"
          className="flex-1 items-center justify-center bg-card border border-border rounded-xl active:bg-muted"
        >
          <Ionicons name="add" size={32} color={colors.mutedForeground} />
        </Pressable>
      </Tile>

      {photoTiles.map((tile) => (
        <PhotoTile
          key={tile.key}
          image={tile.image}
          imageIndex={tile.imageIndex}
          pending={tile.pending}
          onPressImage={onPressImage}
          onRetry={onRetry}
        />
      ))}
    </View>
  );
}
