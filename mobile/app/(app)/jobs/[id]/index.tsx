import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, View } from 'react-native';
import { Button, FieldRow, Separator, StatusPill, Text } from '../../../../components/ui';
import { STATUS_CONFIG, type Status } from '../../../../components/ui/status-pill';
import { useJobDetail } from '../../../../lib/hooks/useJobDetail';
import { useJobLineItemSummary } from '../../../../lib/hooks/useJobLineItemSummary';
import { useUpdateJob } from '../../../../lib/hooks/useUpdateJob';


type FieldValues = {
  insured_name: string;
  insured_phone: string;
  property_address: string;
  date_of_loss: string;
  insurance_company: string;
  claim_number: string;
  adjuster_name: string;
  adjuster_phone: string;
};

export default function JobDetailScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const { job, isLoading: jobLoading, error } = useJobDetail(id);
  const { itemSelectedByRoom, jobLevelItems, isLoading: summaryLoading } = useJobLineItemSummary(id);
  const updateJob = useUpdateJob(id);

  const [statusOpen, setStatusOpen] = useState(false);
  const [pendingStatus, setPendingStatus] = useState<Status | null>(null);
  const [savingFields, setSavingFields] = useState<Set<string>>(new Set());
  const [savedFields, setSavedFields] = useState<Set<string>>(new Set());

  const [fieldValues, setFieldValues] = useState<FieldValues>({
    insured_name: '',
    insured_phone: '',
    property_address: '',
    date_of_loss: '',
    insurance_company: '',
    claim_number: '',
    adjuster_name: '',
    adjuster_phone: '',
  });

  useEffect(() => {
    if (job) {
      setFieldValues({
        insured_name: job.insured_name ?? '',
        insured_phone: job.insured_phone ?? '',
        property_address: job.property_address ?? '',
        date_of_loss: job.date_of_loss ?? '',
        insurance_company: job.insurance_company ?? '',
        claim_number: job.claim_number ?? '',
        adjuster_name: job.adjuster_name ?? '',
        adjuster_phone: job.adjuster_phone ?? '',
      });
    }
  }, [job?.id]); // eslint-disable-line react-hooks/exhaustive-deps

  // Clear optimistic status once the server confirms (or reverts) the change
  useEffect(() => {
    setPendingStatus(null);
  }, [job?.status]);

  if (jobLoading || summaryLoading) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <ActivityIndicator size="large" />
      </View>
    );
  }

  if (error || !job) {
    return (
      <View className="flex-1 items-center justify-center bg-background">
        <Text className="text-base text-muted-foreground">
          {error?.message ?? 'Job not found.'}
        </Text>
      </View>
    );
  }

  const displayStatus = pendingStatus ?? job.status;
  const roomCount = job.rooms.length;

  function handleFieldChange(field: keyof FieldValues, value: string) {
    setFieldValues(prev => ({ ...prev, [field]: value }));
  }

  function handleFieldBlur(field: keyof FieldValues) {
    const current = fieldValues[field];
    const original = (job as Record<string, unknown>)[field] as string ?? '';
    if (current === original) return;

    setSavingFields(prev => new Set([...prev, field]));
    updateJob.mutate(
      { [field]: current || null },
      {
        onSuccess: () => {
          setSavingFields(prev => {
            const next = new Set(prev);
            next.delete(field);
            return next;
          });
          setSavedFields(prev => new Set([...prev, field]));
          setTimeout(() => {
            setSavedFields(prev => {
              const next = new Set(prev);
              next.delete(field);
              return next;
            });
          }, 1800);
        },
        onError: () => {
          setSavingFields(prev => {
            const next = new Set(prev);
            next.delete(field);
            return next;
          });
        },
      },
    );
  }

  return (
    <View className="flex-1 bg-background">
      <Stack.Screen options={{ title: job.insured_name ?? '(No name)' }} />

      {/* Name + status row */}
      <View className="px-4 pt-5 flex-row items-start justify-between gap-3">
        <Text className="text-3xl font-bold text-foreground flex-1">
          {job.insured_name ?? '(No name)'}
        </Text>

        {/* Status pill + dropdown — z-50 so dropdown floats above scroll content */}
        <View className="z-50 mt-1">
          <Pressable onPress={() => setStatusOpen(o => !o)}>
            <StatusPill status={displayStatus} chevron={statusOpen ? 'up' : 'down'} />
          </Pressable>

          {statusOpen && (
            <View
              className="absolute right-0 bg-card border border-border rounded-xl overflow-hidden z-50"
              style={{ top: '100%', marginTop: 6, minWidth: 140 }}
            >
              {(Object.keys(STATUS_CONFIG) as Status[]).map(s => {
                const cfg = STATUS_CONFIG[s];
                const isSelected = displayStatus === s;
                return (
                  <Pressable
                    key={s}
                    className={`flex-row items-center gap-2.5 px-5 py-4 ${isSelected ? 'bg-muted/50' : ''}`}
                    onPress={() => {
                      setPendingStatus(s);
                      updateJob.mutate({ status: s }, {
                        onError: () => setPendingStatus(null),
                      });
                      setStatusOpen(false);
                    }}
                  >
                    <View className={`w-1.5 h-1.5 rounded-full ${cfg.dot}`} />
                    <Text className={`text-sm font-semibold uppercase ${isSelected ? cfg.text : 'text-hint'}`}>
                      {s}
                    </Text>
                  </Pressable>
                );
              })}
            </View>
          )}
        </View>
      </View>

      {/* Divider */}
      <View className="h-px bg-border mt-3" />

      <ScrollView
        contentContainerStyle={{ paddingBottom: 40 }}
        onScrollBeginDrag={() => setStatusOpen(false)}
      >
        {/* ROOMS */}
        <View className="px-4 pt-4">
          <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
            Rooms
          </Text>
          <View className="bg-card rounded-2xl border border-border overflow-hidden">
            {job.rooms.map((room, index) => {
              const count = itemSelectedByRoom[room.id] ?? 0;
              return (
                <View key={room.id}>
                  {index > 0 && <Separator />}
                  <Pressable
                    className="flex-row items-center px-4 py-4"
                    onPress={() => router.push(`/jobs/${id}/rooms/${room.id}`)}
                  >
                    <View className="flex-1">
                      <Text className="text-base font-semibold text-foreground">{room.name}</Text>
                      <Text className="text-sm text-muted-foreground mt-0.5">
                        {count} item{count !== 1 ? 's' : ''}
                      </Text>
                    </View>
                    <Text className="text-muted-foreground text-xl leading-none">›</Text>
                  </Pressable>
                </View>
              );
            })}
            {roomCount > 0 && <Separator />}
            <View className="px-4 py-3">
              <Button
                variant="outline"
                size="sm"
                className="self-start"
                onPress={() => router.push(`/jobs/${id}/rooms/new`)}
              >
                + Add Room
              </Button>
            </View>
          </View>
        </View>

        {/* JOB-LEVEL ITEMS */}
        <View className="px-4 pt-4">
          <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
            Job-Level Items
          </Text>
          <View className="bg-card rounded-2xl border border-border overflow-hidden">
            {jobLevelItems.map((item, index) => (
              <View key={item.id}>
                {index > 0 && <Separator />}
                <View className="flex-row items-center px-4 py-3">
                  <Text className="flex-1 text-base text-foreground">{item.name}</Text>
                  <View className="w-16 border border-border rounded-lg bg-muted items-center px-2 py-1.5">
                    <Text className="text-sm text-foreground text-center">
                      {item.quantity || '—'}
                    </Text>
                  </View>
                </View>
              </View>
            ))}
            {jobLevelItems.length > 0 && <Separator />}
            <View className="px-4 py-3">
              <Button
                variant="outline"
                size="sm"
                className="self-start"
                onPress={() => router.push(`/jobs/${id}/rooms/job`)}
              >
                {jobLevelItems.length > 0 ? '+ Edit Items' : '+ Add Items'}
              </Button>
            </View>
          </View>
        </View>

        {/* JOB DETAILS */}
        <View className="px-4 pt-4">
          <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
            Job Details
          </Text>
          <View className="bg-card rounded-2xl border border-border overflow-hidden">
            <FieldRow
              label="Name"
              value={fieldValues.insured_name}
              placeholder="Last, First"
              onChangeText={v => handleFieldChange('insured_name', v)}
              onBlur={() => handleFieldBlur('insured_name')}
              saving={savingFields.has('insured_name')}
              saved={savedFields.has('insured_name')}
            />
            <FieldRow
              label="Phone"
              value={fieldValues.insured_phone}
              placeholder="(555) 000-0000"
              keyboardType="phone-pad"
              onChangeText={v => handleFieldChange('insured_phone', v)}
              onBlur={() => handleFieldBlur('insured_phone')}
              saving={savingFields.has('insured_phone')}
              saved={savedFields.has('insured_phone')}
            />
            <FieldRow
              label="Address"
              value={fieldValues.property_address}
              placeholder="123 Main St, City, ST"
              onChangeText={v => handleFieldChange('property_address', v)}
              onBlur={() => handleFieldBlur('property_address')}
              saving={savingFields.has('property_address')}
              saved={savedFields.has('property_address')}
            />
            <FieldRow
              label="Date of Loss"
              value={fieldValues.date_of_loss}
              placeholder="MM/DD/YYYY"
              onChangeText={v => handleFieldChange('date_of_loss', v)}
              onBlur={() => handleFieldBlur('date_of_loss')}
              saving={savingFields.has('date_of_loss')}
              saved={savedFields.has('date_of_loss')}
              last
            />
          </View>
        </View>

        {/* INSURANCE */}
        <View className="px-4 pt-4">
          <Text className="text-xs font-semibold text-hint uppercase tracking-widest mb-2">
            Insurance
          </Text>
          <View className="bg-card rounded-2xl border border-border overflow-hidden">
            <FieldRow
              label="Company"
              value={fieldValues.insurance_company}
              placeholder="Insurance Co."
              onChangeText={v => handleFieldChange('insurance_company', v)}
              onBlur={() => handleFieldBlur('insurance_company')}
              saving={savingFields.has('insurance_company')}
              saved={savedFields.has('insurance_company')}
            />
            <FieldRow
              label="Claim #"
              value={fieldValues.claim_number}
              placeholder="CL-2025-XXXXX"
              onChangeText={v => handleFieldChange('claim_number', v)}
              onBlur={() => handleFieldBlur('claim_number')}
              saving={savingFields.has('claim_number')}
              saved={savedFields.has('claim_number')}
            />
            <FieldRow
              label="Adjuster"
              value={fieldValues.adjuster_name}
              placeholder="Last, First"
              onChangeText={v => handleFieldChange('adjuster_name', v)}
              onBlur={() => handleFieldBlur('adjuster_name')}
              saving={savingFields.has('adjuster_name')}
              saved={savedFields.has('adjuster_name')}
            />
            <FieldRow
              label="Adj. Phone"
              value={fieldValues.adjuster_phone}
              placeholder="(555) 000-0000"
              keyboardType="phone-pad"
              onChangeText={v => handleFieldChange('adjuster_phone', v)}
              onBlur={() => handleFieldBlur('adjuster_phone')}
              saving={savingFields.has('adjuster_phone')}
              saved={savedFields.has('adjuster_phone')}
              last
            />
          </View>
        </View>
      </ScrollView>
    </View>
  );
}
