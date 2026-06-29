// Lightweight structured logger.
//
// This is intentionally a thin wrapper over `console` with a single swap-point
// (`emit`) so a real crash/error-reporting backend (e.g. Sentry) can be wired in
// later without touching any call sites. Prefer this over calling `console`
// directly so that every log carries a level and optional structured context.

type LogLevel = 'info' | 'warn' | 'error';

function emit(level: LogLevel, message: string, context?: unknown) {
  // Single integration point — replace this body to forward to a reporting
  // service. Until then, log to the console so failures are observable in dev.
  // eslint-disable-next-line no-console
  console[level](`[${level}] ${message}`, context ?? '');
}

export const logger = {
  info: (message: string, context?: unknown) => emit('info', message, context),
  warn: (message: string, context?: unknown) => emit('warn', message, context),
  error: (message: string, context?: unknown) => emit('error', message, context),
};
