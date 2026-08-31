/**
 * Maps a Clerk sign-in status to human-readable copy that names the obstacle
 * and the next action, without exposing the raw Clerk enum.
 */
export function describeSignInStatus(status: string): string {
  switch (status) {
    case "needs_second_factor":
      return "Two-factor authentication is required but not supported in the app yet. Contact your administrator.";
    case "needs_new_password":
      return "Your password must be reset before signing in. Contact your administrator.";
    case "needs_first_factor":
      return "Additional verification is required. Contact your administrator.";
    default:
      return "Could not complete sign-in. Please contact your administrator.";
  }
}
