import { useAuth } from "@clerk/clerk-expo";
import { useQueryClient } from "@tanstack/react-query";
import Constants from "expo-constants";
import { Stack, useRouter } from "expo-router";
import { useState } from "react";
import {
  Alert,
  Linking,
  Platform,
  ScrollView,
  TouchableOpacity,
  View,
} from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMe } from "../../lib/hooks/useMe";
import { API_ORIGIN } from "../../lib/config";
import { logger } from "../../lib/logger";
import { useTheme } from "../../lib/theme-context";
import { BackButton, FieldRow, ListCard, Text } from "../../components/ui";

const SUPPORT_EMAIL = "support@reclaim.construction";
const PRIVACY_POLICY_URL = `${API_ORIGIN}/privacy`;

const version = Constants.expoConfig?.version ?? "1.0.0";
const build = Constants.expoConfig?.ios?.buildNumber ?? "0";
const versionString = `v${version} (build ${build})`;

function SectionLabel({ children }: { children: string }) {
  return (
    <Text className="text-micro text-hint uppercase tracking-widest mb-2">
      {children}
    </Text>
  );
}

function IconContainer({
  name,
}: {
  name: React.ComponentProps<typeof Ionicons>["name"];
}) {
  const colors = useTheme();
  return (
    <View className="w-8 h-8 rounded-lg bg-muted items-center justify-center">
      <Ionicons name={name} size={16} color={colors.foreground} />
    </View>
  );
}

type ActionRowProps = {
  icon: React.ComponentProps<typeof Ionicons>["name"];
  label: string;
  destructive?: boolean;
  onPress?: () => void;
  last?: boolean;
};

function ActionRow({
  icon,
  label,
  destructive = false,
  onPress,
  last = false,
}: ActionRowProps) {
  const colors = useTheme();
  const iconContainerClass = destructive
    ? "w-8 h-8 rounded-lg items-center justify-center mr-3 bg-destructive/15"
    : "w-8 h-8 rounded-lg bg-muted items-center justify-center mr-3";
  const iconColor = destructive ? colors.destructive : colors.foreground;
  const labelClass = destructive
    ? "flex-1 text-body text-destructive"
    : "flex-1 text-body text-foreground";

  const inner = (
    <>
      <View className={iconContainerClass}>
        <Ionicons name={icon} size={16} color={iconColor} />
      </View>
      <Text className={labelClass}>{label}</Text>
      <Ionicons
        name="chevron-forward"
        size={16}
        color={colors.foregroundHint}
      />
    </>
  );

  const rowClass = `flex-row items-center px-4 py-[14px] ${last ? "" : "border-b border-border"}`;

  if (!onPress) {
    return <View className={rowClass}>{inner}</View>;
  }

  return (
    <TouchableOpacity
      className={rowClass}
      activeOpacity={0.7}
      onPress={onPress}
    >
      {inner}
    </TouchableOpacity>
  );
}

export default function SettingsScreen() {
  const { signOut } = useAuth();
  const router = useRouter();
  const { me, error } = useMe();
  const queryClient = useQueryClient();
  const [signingOut, setSigningOut] = useState(false);

  async function handleSignOut() {
    setSigningOut(true);
    try {
      await Promise.race([
        signOut().catch(() => {}),
        new Promise<void>((_, reject) =>
          setTimeout(() => reject(new Error('Sign-out timed out')), 10_000),
        ),
      ]);
      router.replace('/(auth)/sign-in');
      queryClient.clear();
    } catch (error) {
      logger.error('Settings sign-out failed', error);
      Alert.alert("Couldn't sign out", 'Check your connection and try again.');
    } finally {
      setSigningOut(false);
    }
  }

  return (
    <>
      <Stack.Screen
        options={{
          headerLeft: () => <BackButton fallbackHref="/" label="Jobs" />,
        }}
      />
      <ScrollView
        className="flex-1 bg-background"
        contentContainerStyle={{
          paddingHorizontal: 16,
          paddingTop: 24,
          paddingBottom: 48,
        }}
        showsVerticalScrollIndicator={false}
      >
        <SectionLabel>Account</SectionLabel>
        <ListCard>
          <FieldRow
            label="Name"
            value={me?.name ?? ""}
            readOnly
            locked
            leading={<IconContainer name="person" />}
          />
          <FieldRow
            label="Email"
            value={me?.email ?? ""}
            readOnly
            locked
            leading={<IconContainer name="mail" />}
          />
          <FieldRow
            label="Company"
            value={me?.company ?? ""}
            readOnly
            locked
            last
            leading={<IconContainer name="business" />}
          />
        </ListCard>
        <Text
          className={`text-micro mt-2 mb-6 ${error ? "text-destructive" : "text-hint"}`}
        >
          {error
            ? `Couldn't load your account details: ${error.message}`
            : "Account details are managed by your administrator."}
        </Text>

        <SectionLabel>Support</SectionLabel>
        <ListCard>
          <ActionRow
            icon="shield-checkmark-outline"
            label="Privacy Policy"
            onPress={() => {
              Linking.openURL(PRIVACY_POLICY_URL).catch((error) => {
                logger.error("failed to open privacy policy", error);
                Alert.alert(
                  "Privacy Policy",
                  `Visit ${PRIVACY_POLICY_URL}`,
                );
              });
            }}
          />
          <ActionRow
            icon="bug"
            label="Report a Bug"
            onPress={() => {
              const body = [
                "What happened? What did you expect instead?",
                "",
                "",
                "Steps to reproduce:",
                "1. ",
                "2. ",
                "3. ",
                "",
                `---`,
                `App: ${versionString}`,
                `iOS: ${Platform.Version}`,
              ].join("\n");
              const url = `mailto:${SUPPORT_EMAIL}?subject=${encodeURIComponent("Bug Report – Reclaim")}&body=${encodeURIComponent(body)}`;
              Linking.openURL(url).catch((err) => {
                logger.error("failed to open mail composer", err);
                Alert.alert("Report a Bug", `Email ${SUPPORT_EMAIL}`);
              });
            }}
          />
          <FieldRow
            label="About"
            value={versionString}
            readOnly
            last
            leading={<IconContainer name="information-circle" />}
          />
        </ListCard>

        <ListCard className="mt-4">
          <ActionRow
            icon="exit-outline"
            label={signingOut ? "Signing Out..." : "Sign Out"}
            destructive
            onPress={signingOut ? undefined : handleSignOut}
            last
          />
        </ListCard>
      </ScrollView>
    </>
  );
}
