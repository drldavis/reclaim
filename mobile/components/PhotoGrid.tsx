import { Ionicons } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { useState } from 'react';
import { ActivityIndicator, Pressable, StyleSheet, View } from 'react-native';
import { cn } from '../lib/cn';
import { useTheme } from '../lib/theme-context';
import type { RoomPhoto } from '../lib/hooks/useRoomImages';

type PhotoGridProps = {
  photos: RoomPhoto[];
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
  photo: RoomPhoto;
  imageIndex?: number;
  onPressImage: (index: number) => void;
  onRetry: (localId: string) => void;
};

function PhotoTile({ photo, imageIndex, onPressImage, onRetry }: PhotoTileProps) {
  const colors = useTheme();
  const [remoteDisplayed, setRemoteDisplayed] = useState(!photo.localUri);
  const image = photo.status === 'ready' ? photo.image : null;

  return (
    <Tile>
      <Pressable
        onPress={
          image && imageIndex !== undefined
            ? () => onPressImage(imageIndex)
            : photo.status === 'failed'
              ? () => onRetry(photo.key)
              : undefined
        }
        accessibilityLabel={photo.status === 'failed' ? 'Retry Upload' : undefined}
        className="flex-1"
      >
        {image ? (
          <Image
            source={{ uri: image.url, cacheKey: image.id }}
            style={StyleSheet.absoluteFill}
            contentFit="cover"
            transition={100}
            onDisplay={() => setRemoteDisplayed(true)}
          />
        ) : null}

        {photo.localUri && !remoteDisplayed ? (
          <Image
            source={{ uri: photo.localUri }}
            style={StyleSheet.absoluteFill}
            contentFit="cover"
          />
        ) : null}

        {photo.status === 'uploading' ? (
          <View className="absolute inset-0 items-center justify-center bg-background/60">
            <ActivityIndicator color={colors.foreground} />
          </View>
        ) : null}

        {photo.status === 'failed' ? (
          <View className="absolute inset-0 items-center justify-center gap-1 bg-background/70">
            <Ionicons name="refresh-circle-outline" size={28} color={colors.destructive} />
          </View>
        ) : null}
      </Pressable>
    </Tile>
  );
}

export function PhotoGrid({
  photos,
  onAdd,
  onPressImage,
  onRetry,
  className,
}: PhotoGridProps) {
  const colors = useTheme();
  let imageIndex = 0;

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

      {photos.map((photo) => {
        const currentImageIndex = photo.status === 'ready' ? imageIndex++ : undefined;
        return (
          <PhotoTile
            key={photo.key}
            photo={photo}
            imageIndex={currentImageIndex}
            onPressImage={onPressImage}
            onRetry={onRetry}
          />
        );
      })}
    </View>
  );
}
