#!/usr/bin/env node
/**
 * Screenshot verification tool for the Reclaim mobile app.
 *
 * Navigates the booted iOS simulator to a screen via deep link, waits for
 * render, and captures a screenshot. Claude can then read the PNG and compare
 * it against the design in docs/planning/mobile-interface-design.md.
 *
 * Prerequisites:
 *   - Simulator is running: cd mobile && npm run ios
 *   - User is signed in (one-time manual step)
 *   - Docker Postgres is running for auto ID resolution: make docker-up
 *
 * Usage:
 *   node scripts/screenshot.mjs screen <name> [--id <uuid>] [--room-id <uuid>]
 *   node scripts/screenshot.mjs flow <name>  [--id <uuid>] [--room-id <uuid>]
 *   node scripts/screenshot.mjs all          [--id <uuid>] [--room-id <uuid>]
 *
 * Or via npm scripts (from mobile/):
 *   npm run screenshot <screen>
 *   npm run screenshot:flow <flow>
 *   npm run screenshot:all
 */

import { execSync } from 'child_process';
import { existsSync, mkdirSync, readFileSync } from 'fs';
import { dirname, join, resolve } from 'path';
import { fileURLToPath } from 'url';
import { SCREENS, FLOWS } from './screenshot.config.mjs';

const __dirname = dirname(fileURLToPath(import.meta.url));
const MOBILE_DIR = resolve(__dirname, '..');
const REPO_ROOT = resolve(MOBILE_DIR, '..');
const OUTPUT_DIR = join(MOBILE_DIR, 'screenshots');

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function sleep(ms) {
  return new Promise((r) => setTimeout(r, ms));
}

function exec(cmd) {
  execSync(cmd, { stdio: 'inherit' });
}

async function reloadApp() {
  exec(`osascript -e 'tell application "Simulator" to activate'`);
  await sleep(200);
  exec(`osascript -e 'tell application "System Events" to keystroke "d" using command down'`);
  await sleep(600);
  exec(`osascript -e 'tell application "System Events" to key code 125'`); // arrow down
  await sleep(100);
  exec(`osascript -e 'tell application "System Events" to key code 36'`);  // return
  await sleep(2500);
}

async function openUrl(url) {
  exec(`xcrun simctl openurl booted "${url}"`);
  // iOS shows an "Open in 'mobile'?" confirmation dialog when routing a custom
  // URL scheme through the system dispatcher. Dismiss it automatically.
  await sleep(400);
  try {
    execSync(
      `osascript -e 'tell application "System Events" to tell process "Simulator" to click button "Open" of sheet 1 of window 1'`,
      { stdio: 'pipe' }
    );
  } catch {
    // No dialog appeared — app was already in foreground, nothing to dismiss.
  }
}

function takeScreenshot(outputPath) {
  ensureDir(dirname(outputPath));
  exec(`xcrun simctl io booted screenshot "${outputPath}"`);
  console.log(`  → ${outputPath}`);
}

function ensureDir(dir) {
  if (!existsSync(dir)) mkdirSync(dir, { recursive: true });
}

// ---------------------------------------------------------------------------
// Environment / ID resolution
// ---------------------------------------------------------------------------

function loadEnv() {
  const envPath = join(REPO_ROOT, '.env.local');
  if (!existsSync(envPath)) return {};
  const env = {};
  for (const line of readFileSync(envPath, 'utf8').split('\n')) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith('#')) continue;
    const eqIdx = trimmed.indexOf('=');
    if (eqIdx === -1) continue;
    const key = trimmed.slice(0, eqIdx).trim();
    const value = trimmed.slice(eqIdx + 1).trim();
    env[key] = value;
  }
  return env;
}

function queryDb(sql, databaseUrl) {
  try {
    return execSync(`psql "${databaseUrl}" -t -c "${sql}"`, { stdio: ['pipe', 'pipe', 'pipe'] })
      .toString()
      .trim();
  } catch (e) {
    return null;
  }
}

function resolveIds(flags, env) {
  const databaseUrl = env.DATABASE_URL;
  let jobId = flags['--id'];
  let roomId = flags['--room-id'];

  if (!jobId) {
    if (!databaseUrl) {
      throw new Error(
        'Cannot auto-resolve job ID: DATABASE_URL not found in .env.local\n' +
        'Pass it manually: npm run screenshot -- job-detail --id <uuid>'
      );
    }
    jobId = queryDb('SELECT id FROM jobs ORDER BY created_at DESC LIMIT 1', databaseUrl);
    if (!jobId) {
      throw new Error(
        'No jobs found in database. Create a job first, or pass --id manually.'
      );
    }
  }

  if (!roomId) {
    if (databaseUrl) {
      const result = queryDb(
        `SELECT r->>'id' FROM jobs, jsonb_array_elements(rooms) r WHERE id='${jobId}' LIMIT 1`,
        databaseUrl
      );
      roomId = result || null; // treat empty string as null
    }
    // roomId may remain null — only required for room-detail screen
  }

  return { jobId, roomId };
}

// ---------------------------------------------------------------------------
// Core commands
// ---------------------------------------------------------------------------

async function runScreen(name, ids, outputPath, reload = false) {
  const screen = SCREENS[name];
  if (!screen) {
    throw new Error(`Unknown screen "${name}". Available: ${Object.keys(SCREENS).join(', ')}`);
  }

  if (reload) await reloadApp();
  const url = screen.url(ids);
  console.log(`[${name}] ${url}`);
  openUrl(url);
  await sleep(screen.wait);
  takeScreenshot(outputPath ?? join(OUTPUT_DIR, `${name}.png`));
}

async function runFlow(name, ids, reload = false) {
  const steps = FLOWS[name];
  if (!steps) {
    throw new Error(`Unknown flow "${name}". Available: ${Object.keys(FLOWS).join(', ')}`);
  }

  const flowDir = join(OUTPUT_DIR, 'flows', name);
  console.log(`[flow:${name}]`);
  for (const step of steps) {
    await runScreen(step.screen, ids, join(flowDir, `${step.label}.png`), reload);
  }
}

async function runAll(ids, reload = false) {
  console.log('[all screens]');
  for (const name of Object.keys(SCREENS)) {
    const screen = SCREENS[name];
    if (screen.needsRoom && !ids.roomId) {
      console.log(`  skipping ${name} (no room ID available)`);
      continue;
    }
    await runScreen(name, ids, undefined, reload);
  }
}

// ---------------------------------------------------------------------------
// Argument parsing
// ---------------------------------------------------------------------------

function parseArgs(argv) {
  const args = argv.slice(2);
  const command = args[0];
  const name = args[1] && !args[1].startsWith('--') ? args[1] : undefined;
  const reload = args.includes('--reload');
  const flags = {};
  for (let i = 0; i < args.length; i++) {
    if (args[i].startsWith('--') && args[i + 1] && !args[i + 1].startsWith('--')) {
      flags[args[i]] = args[i + 1];
      i++;
    }
  }
  return { command, name, flags, reload };
}

// ---------------------------------------------------------------------------
// Entry point
// ---------------------------------------------------------------------------

async function main() {
  const { command, name, flags, reload } = parseArgs(process.argv);

  if (!command || command === 'help') {
    console.log(`
Usage:
  node scripts/screenshot.mjs screen <name> [--id <uuid>] [--room-id <uuid>]
  node scripts/screenshot.mjs flow <name>  [--id <uuid>] [--room-id <uuid>]
  node scripts/screenshot.mjs all          [--id <uuid>] [--room-id <uuid>]

Screens: ${Object.keys(SCREENS).join(', ')}
Flows:   ${Object.keys(FLOWS).join(', ')}

Screenshots are saved to mobile/screenshots/ (gitignored).
    `.trim());
    return;
  }

  const env = loadEnv();

  // Resolve IDs lazily — only needed for screens that require them
  let ids = { jobId: flags['--id'], roomId: flags['--room-id'] };
  const needsJob = command === 'all' ||
    (command === 'screen' && SCREENS[name]?.needsJob) ||
    (command === 'flow');

  if (needsJob && !ids.jobId) {
    ids = resolveIds(flags, env);
  }

  switch (command) {
    case 'screen':
      if (!name) throw new Error('screen command requires a screen name');
      await runScreen(name, ids, undefined, reload);
      break;
    case 'flow':
      if (!name) throw new Error('flow command requires a flow name');
      await runFlow(name, ids, reload);
      break;
    case 'all':
      await runAll(ids, reload);
      break;
    default:
      throw new Error(`Unknown command "${command}". Use: screen, flow, all`);
  }
}

main().catch((err) => {
  console.error(`Error: ${err.message}`);
  process.exit(1);
});
