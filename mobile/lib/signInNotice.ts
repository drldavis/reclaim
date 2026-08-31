// A tiny module for passing a one-time message to the sign-in screen.
//
// It exists so the sign-in screen can be reached by both imperative navigation
// (from the auth-error handler) and declarative redirects (from route guards)
// without the message being lost if the two race. Callers set the notice before
// navigating; the sign-in screen consumes it once on mount.

let pendingNotice: string | null = null;

export function setSignInNotice(message: string) {
  pendingNotice = message;
}

export function consumeSignInNotice(): string | null {
  const notice = pendingNotice;
  pendingNotice = null;
  return notice;
}
