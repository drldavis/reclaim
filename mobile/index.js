if (process.env.EXPO_PUBLIC_STORYBOOK_ENABLED === 'true') {
  const { registerRootComponent } = require('expo');
  const StorybookUI = require('./.storybook').default;
  registerRootComponent(StorybookUI);
} else {
  require('expo-router/entry');
}
