import { Pressable, View } from 'react-native';
import {
  formatJobReportGeneratedAt,
  largeJobReportMessage,
  pendingPhotoUploadMessage,
  type JobReport,
} from '../lib/jobReport';
import { Button, ListCard, Text } from './ui';

type JobReportCardProps = {
  report: JobReport | null;
  isLoading: boolean;
  hasLoadError: boolean;
  photoCount: number;
  pendingCount: number;
  isGenerating: boolean;
  isViewing: boolean;
  onGenerate: () => void;
  onView: () => void;
  onRetryLoad: () => void;
};

function jobReportStatus(report: JobReport | null, isLoading: boolean, hasLoadError: boolean) {
  if (hasLoadError) return 'Couldn’t load report status';
  if (isLoading) return 'Loading report…';
  if (report) return `Generated ${formatJobReportGeneratedAt(report.generated_at)}`;
  return 'Not generated';
}

export function JobReportCard({
  report,
  isLoading,
  hasLoadError,
  photoCount,
  pendingCount,
  isGenerating,
  isViewing,
  onGenerate,
  onView,
  onRetryLoad,
}: JobReportCardProps) {
  const pendingMessage = pendingPhotoUploadMessage(pendingCount);
  const largeReportMessage = largeJobReportMessage(photoCount);
  const status = jobReportStatus(report, isLoading, hasLoadError);

  return (
    <ListCard className="px-4 py-4">
      <Text className="text-body font-semibold text-foreground">Job Report</Text>
      <Text className="text-footnote text-muted-foreground mt-1">{status}</Text>
      {hasLoadError ? (
        <Pressable accessibilityRole="button" onPress={onRetryLoad}>
          <Text className="text-footnote text-primary mt-1">Tap to retry</Text>
        </Pressable>
      ) : null}
      {pendingMessage ? (
        <Text className="text-footnote text-primary mt-1">{pendingMessage}</Text>
      ) : null}
      {largeReportMessage ? (
        <Text className="text-footnote text-muted-foreground mt-1">{largeReportMessage}</Text>
      ) : null}

      <View className="flex-row gap-3 mt-4">
        <Button
          className="flex-1"
          loading={isGenerating}
          disabled={isLoading || hasLoadError || pendingCount > 0}
          onPress={onGenerate}
        >
          {report ? 'Regenerate' : 'Generate'}
        </Button>
        <Button
          className="flex-1"
          variant="outline"
          loading={isViewing}
          disabled={!report}
          onPress={onView}
        >
          View
        </Button>
      </View>
    </ListCard>
  );
}
