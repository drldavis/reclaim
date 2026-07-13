import { Ionicons } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { ActivityIndicator, Pressable, View } from 'react-native';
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

export function PhotoGrid({
  images,
  pending,
  onAdd,
  onPressImage,
  onRetry,
  className,
}: PhotoGridProps) {
  const colors = useTheme();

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

      {images.map((img, index) => (
        <Tile key={img.id}>
          <Pressable onPress={() => onPressImage(index)} className="flex-1">
            {/* cacheKey is load-bearing: presigned URLs rotate on every fetch
                and would otherwise bust the cache and re-download. */}
            <Image
              source={{ uri: img.url, cacheKey: img.id }}
              style={{ flex: 1 }}
              contentFit="cover"
              transition={100}
            />
          </Pressable>
        </Tile>
      ))}

      {pending.map((p) =>
        p.status === 'uploading' ? (
          <Tile key={p.localId}>
            <Image source={{ uri: p.uri }} style={{ flex: 1 }} contentFit="cover" />
            <View className="absolute inset-0 items-center justify-center bg-background/60">
              <ActivityIndicator color={colors.foreground} />
            </View>
          </Tile>
        ) : (
          <Tile key={p.localId}>
            <Pressable
              onPress={() => onRetry(p.localId)}
              accessibilityLabel="Retry Upload"
              className="flex-1"
            >
              <Image source={{ uri: p.uri }} style={{ flex: 1 }} contentFit="cover" />
              <View className="absolute inset-0 items-center justify-center gap-1 bg-background/70">
                <Ionicons name="refresh-circle-outline" size={28} color={colors.destructive} />
              </View>
            </Pressable>
          </Tile>
        ),
      )}
    </View>
  );
}
