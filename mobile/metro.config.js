const { getDefaultConfig } = require('expo/metro-config');
const { withNativeWind } = require('nativewind/metro');
const { withStorybook } = require('@storybook/react-native/metro/withStorybook');

let config = getDefaultConfig(__dirname);

config = withNativeWind(config, { input: './global.css' });

config = withStorybook(config, {
  enabled: process.env.EXPO_PUBLIC_STORYBOOK_ENABLED === 'true',
  configPath: './.storybook',
});

// Release-only credentials files (.env.release.local, etc.) live in the
// project root for release-ios.sh to `source`. They're not real env files
// Expo's loader recognizes, but Metro still tries to transform them as JS
// if anything causes it to crawl them, which fails on the leading `#`.
const existingBlockList = config.resolver.blockList
  ? [].concat(config.resolver.blockList)
  : [];
config.resolver.blockList = [...existingBlockList, /\.env\.release.*\.local$/];

module.exports = config;
