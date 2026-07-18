import { Ionicons } from '@expo/vector-icons';
import { CameraView, useCameraPermissions } from 'expo-camera';
import { Image } from 'expo-image';
import { useEffect, useRef, useState } from 'react';
import {
  ActivityIndicator,
  Alert,
  Modal,
  Pressable,
  View,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { PhotoViewer } from './PhotoViewer';
import { Text } from './ui';

type Shot = {
  uri: string;
};

type CameraCaptureModalProps = {
  visible: boolean;
  onClose: () => void;
  onDone: (shots: Shot[]) => void;
};

export function CameraCaptureModal({
  visible,
  onClose,
  onDone,
}: CameraCaptureModalProps) {
  const insets = useSafeAreaInsets();
  const cameraRef = useRef<CameraView>(null);
  const captureInProgress = useRef(false);
  const permissionRequestStarted = useRef(false);
  const [permission, requestPermission] = useCameraPermissions();
  const [cameraReady, setCameraReady] = useState(false);
  const [isCapturing, setIsCapturing] = useState(false);
  const [torchEnabled, setTorchEnabled] = useState(false);
  const [shots, setShots] = useState<Shot[]>([]);
  const [viewerIndex, setViewerIndex] = useState<number | null>(null);

  useEffect(() => {
    if (visible) return;

    setShots([]);
    setViewerIndex(null);
    setTorchEnabled(false);
    setCameraReady(false);
    setIsCapturing(false);
    captureInProgress.current = false;
    permissionRequestStarted.current = false;
  }, [visible]);

  useEffect(() => {
    if (
      !visible ||
      !permission ||
      permission.granted ||
      permissionRequestStarted.current
    ) {
      return;
    }

    permissionRequestStarted.current = true;
    void requestPermission().then((result) => {
      if (result.granted) return;
      Alert.alert(
        'Camera Access Needed',
        'Enable camera access for Reclaim in Settings to take photos.',
      );
      onClose();
    });
  }, [onClose, permission, requestPermission, visible]);

  const viewerImages = shots.map((shot) => ({ id: shot.uri, url: shot.uri }));

  async function takePhoto() {
    if (
      captureInProgress.current ||
      !cameraReady ||
      !cameraRef.current
    ) {
      return;
    }

    captureInProgress.current = true;
    setIsCapturing(true);
    try {
      const photo = await cameraRef.current.takePictureAsync({ quality: 0.7 });
      setShots((current) => [...current, { uri: photo.uri }]);
    } catch {
      Alert.alert('Unable to Take Photo', 'Please try taking the photo again.');
    } finally {
      captureInProgress.current = false;
      setIsCapturing(false);
    }
  }

  function closeCamera() {
    if (shots.length === 0) {
      onClose();
      return;
    }

    Alert.alert(`Discard ${shots.length} photos?`, undefined, [
      { text: 'Keep Shooting', style: 'cancel' },
      { text: 'Discard', style: 'destructive', onPress: onClose },
    ]);
  }

  function finish() {
    onDone(shots);
    onClose();
  }

  // Deleting mid-review keeps the viewer open: the list shifts the next shot
  // into the current position, so only clamp the index (deleting the last
  // shot) or close (deleting the only shot).
  function deleteShot(imageId: string) {
    const remaining = shots.filter((shot) => shot.uri !== imageId);
    setShots(remaining);
    if (remaining.length === 0) {
      setViewerIndex(null);
    } else {
      setViewerIndex((prev) =>
        prev === null ? null : Math.min(prev, remaining.length - 1),
      );
    }
  }

  const lastShot = shots.at(-1);

  return (
    <Modal
      visible={visible}
      presentationStyle="fullScreen"
      animationType="slide"
      onRequestClose={closeCamera}
    >
      {!permission?.granted ? (
        <View className="flex-1 items-center justify-center bg-black">
          <ActivityIndicator color="#FFFFFF" />
        </View>
      ) : (
        <View className="flex-1 bg-black">
          <CameraView
            ref={cameraRef}
            style={{ flex: 1 }}
            facing="back"
            enableTorch={torchEnabled}
            animateShutter={false}
            onCameraReady={() => setCameraReady(true)}
          />

          <View
            pointerEvents="box-none"
            className="absolute inset-0 justify-between"
            style={{
              paddingTop: insets.top + 8,
              paddingBottom: insets.bottom + 20,
            }}
          >
            <View className="flex-row items-center justify-between px-4">
              <Pressable
                onPress={closeCamera}
                disabled={isCapturing}
                accessibilityLabel="Close Camera"
                className="h-11 w-11 items-center justify-center rounded-full bg-black/60 disabled:opacity-50"
              >
                <Ionicons name="close" size={28} color="#FFFFFF" />
              </Pressable>

              <Pressable
                onPress={() => setTorchEnabled((enabled) => !enabled)}
                accessibilityLabel={
                  torchEnabled ? 'Turn Torch Off' : 'Turn Torch On'
                }
                className="h-11 w-11 items-center justify-center rounded-full bg-black/60"
              >
                <Ionicons
                  name={torchEnabled ? 'flash' : 'flash-outline'}
                  size={24}
                  color={torchEnabled ? '#F5930B' : '#FFFFFF'}
                />
              </Pressable>
            </View>

            <View className="px-6">
              <View className="flex-row items-center justify-between">
                <View className="w-16 items-start">
                  {lastShot ? (
                    <Pressable
                      onPress={() => setViewerIndex(shots.length - 1)}
                      accessibilityLabel={`Review ${shots.length} Photos`}
                      className="h-16 w-16 overflow-hidden rounded-xl border border-white/70"
                    >
                      <Image
                        source={{ uri: lastShot.uri }}
                        style={{ flex: 1 }}
                        contentFit="cover"
                      />
                      <View className="absolute right-1 top-1 min-w-6 items-center rounded-full bg-black/75 px-1.5 py-0.5">
                        <Text className="text-caption font-semibold text-white">
                          {shots.length}
                        </Text>
                      </View>
                    </Pressable>
                  ) : null}
                </View>

                <Pressable
                  onPress={() => void takePhoto()}
                  disabled={isCapturing || !cameraReady}
                  accessibilityLabel="Take Photo"
                  className="h-20 w-20 items-center justify-center rounded-full border-4 border-white disabled:opacity-50"
                >
                  <View className="h-16 w-16 rounded-full bg-white" />
                </Pressable>

                <Pressable
                  onPress={finish}
                  disabled={isCapturing}
                  accessibilityLabel="Done Taking Photos"
                  className="w-16 items-end py-3 disabled:opacity-50"
                >
                  <Text className="text-body font-semibold text-white">
                    Done
                  </Text>
                </Pressable>
              </View>
            </View>
          </View>

          <PhotoViewer
            images={viewerImages}
            initialIndex={viewerIndex ?? 0}
            visible={viewerIndex !== null}
            onClose={() => setViewerIndex(null)}
            onDelete={deleteShot}
          />
        </View>
      )}
    </Modal>
  );
}
