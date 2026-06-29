# reload-sim

Reloads the Expo bundle in the booted iOS simulator via the dev menu. Use this after making code changes to ensure the simulator is running the latest bundle.

## Steps

```bash
osascript -e 'tell application "Simulator" to activate'
sleep 0.2
osascript -e 'tell application "System Events" to keystroke "d" using command down'
sleep 0.6
osascript -e 'tell application "System Events" to key code 125'
sleep 0.1
osascript -e 'tell application "System Events" to key code 36'
sleep 2.5
```

That's it — no screenshot, no navigation. The simulator will have the fresh bundle loaded when done.

## Prerequisites

- iOS simulator is booted and the app is in the foreground
- If the dev menu does not appear, the app may be in the background or the simulator may need focus first
