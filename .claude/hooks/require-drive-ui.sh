#!/usr/bin/env bash
# PreToolUse(Bash) guard: the Maestro CLI must be driven through the `drive-ui`
# command, not ad hoc. drive-ui documents the project-specific traps that cost
# real time when rediscovered — full-string regex matching in `tapOn`, copying
# `accessibilityText` verbatim rather than inventing it from a screenshot,
# dismissing the keyboard before tapping, PHPicker being drivable, seeding data
# via SQL, and never passing clearState (it signs Clerk out).
#
# drive-ui's own workflow runs `maestro`, so this cannot be a blanket block.
# Once the skill is loaded, prefix the command with DRIVE_UI=1 to proceed.
set -uo pipefail

command_text=$(jq -r '.tool_input.command // ""' 2>/dev/null) || exit 0

# Escape hatch: caller has loaded drive-ui and is following it deliberately.
case "$command_text" in
*DRIVE_UI=1*) exit 0 ;;
esac

# Match `maestro` as a command word: start of line, or after whitespace, a
# shell separator, or a path slash. Avoids matching paths like maestro/foo.yaml
# or filenames like test-maestro.
if printf '%s' "$command_text" | grep -qE '(^|[[:space:];&|(/])maestro([[:space:]]|$)'; then
  cat <<'JSON'
{
  "hookSpecificOutput": {
    "hookEventName": "PreToolUse",
    "permissionDecision": "deny",
    "permissionDecisionReason": "Do not call the maestro CLI directly. Invoke the `drive-ui` command first (.claude/commands/drive-ui.md) and follow it — it documents the selector and workflow traps that otherwise cost several failed attempts to rediscover (tapOn is a FULL-string regex; copy accessibilityText verbatim instead of inventing it from a screenshot; dismiss the keyboard before tapping; PHPicker IS drivable; seed data via SQL rather than driving forms; never pass clearState). If you have already loaded drive-ui and are following it, re-run this command with a DRIVE_UI=1 prefix."
  }
}
JSON
fi

exit 0
