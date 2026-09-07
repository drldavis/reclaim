import { Ionicons } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { useState } from 'react';
import { ActivityIndicator, Alert, Pressable, StyleSheet, View } from 'react-native';
import { cn } from '../lib/cn';
import { useTheme } from '../lib/theme-context';
import type { RoomPhoto, RoomPhotoDateGroup } from '../lib/roomPhotos';
import { Text } from './ui';

type PhotoGridProps = {
  groups: RoomPhotoDateGroup[];
  onAdd: () => void;
  onOpenPhoto: (imageRecordId: string) => void;
  onRetryUpload: (localPhotoId: string) => void;
  onDiscardUpload: (localPhotoId: string) => void;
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
  onOpenPhoto: (imageRecordId: string) => void;
  onRetryUpload: (localPhotoId: string) => void;
  onDiscardUpload: (localPhotoId: string) => void;
};

function PhotoTile({ photo, onOpenPhoto, onRetryUpload, onDiscardUpload }: PhotoTileProps) {
  const colors = useTheme();
  const [showLocalPreview, setShowLocalPreview] = useState(!!photo.localUri);

  function handlePress() {
    if (photo.status === 'ready') {
      onOpenPhoto(photo.imageRecord.id);
    } else if (photo.status === 'failed') {
      Alert.alert('Photo Upload Failed', 'Retry this upload or discard the photo?', [
        { text: 'Cancel', style: 'cancel' },
        { text: 'Discard', style: 'destructive', onPress: () => onDiscardUpload(photo.key) },
        { text: 'Retry', onPress: () => onRetryUpload(photo.key) },
      ]);
    }
  }

  return (
    <Tile>
      <Pressable
        onPress={photo.status === 'uploading' ? undefined : handlePress}
        accessibilityLabel={photo.status === 'failed' ? 'Manage Failed Upload' : undefined}
        className="flex-1"
      >
        {photo.status === 'ready' ? (
          <Image
            source={{ uri: photo.imageRecord.url, cacheKey: photo.imageRecord.id }}
            style={StyleSheet.absoluteFill}
            contentFit="cover"
            onDisplay={() => setShowLocalPreview(false)}
          />
        ) : null}

        {/* The API can mark the upload ready before the remote image's first
            painted frame, so keep the local preview mounted until onDisplay. */}
        {photo.localUri && showLocalPreview ? (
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
  groups,
  onAdd,
  onOpenPhoto,
  onRetryUpload,
  onDiscardUpload,
  className,
}: PhotoGridProps) {
  const colors = useTheme();

  return (
    <View className={className}>
      <View className="flex-row flex-wrap -m-1">
        <Tile>
          <Pressable
            onPress={onAdd}
            accessibilityLabel="Add Photo"
            className="flex-1 items-center justify-center bg-card border border-border rounded-xl active:bg-muted"
          >
            <Ionicons name="add" size={32} color={colors.mutedForeground} />
          </Pressable>
        </Tile>
      </View>

      {groups.map((group) => (
        <View key={group.calendarDay} className="mt-4">
          <Text className="text-caption font-medium text-muted-foreground mb-1">
            {group.label}
          </Text>
          <View className="flex-row flex-wrap -m-1">
            {group.photos.map((photo) => (
              <PhotoTile
                key={photo.key}
                photo={photo}
                onOpenPhoto={onOpenPhoto}
                onRetryUpload={onRetryUpload}
                onDiscardUpload={onDiscardUpload}
              />
            ))}
          </View>
        </View>
      ))}
    </View>
  );
}
