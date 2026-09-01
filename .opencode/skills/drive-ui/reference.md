# Drive UI Reference

## Selectors

- `tapOn` text is a full, case-insensitive regex. Use `.*` for partial text.
- Copy an `accessibilityText` from `maestro --device <UDID> hierarchy` rather
  than guessing a selector.
- Use integer percentage points. When duplicate text is unavoidable, use a
  point from the hierarchy bounds.
- Add an `accessibilityLabel` to icon-only or unreachable controls instead of
  relying on coordinates. A pressable wrapper that hides its subtree needs
  `accessible={false}`.

## Forms And Pickers

- Type only after focusing the field. Dismiss the keyboard before pressing a
  control behind it.
- The date picker is a bottom sheet. Its native spinner can require an
  inspected coordinate; do not guess one from a screenshot.

## Failures

- Sign-in view: run `mobile/maestro/sign-in.yaml` with the test credentials.
- Stale bundle: reconnect the dev client to this worktree's Metro port and
  confirm a fresh bundle.
- Loading spinner: start `make ai-dev`.
- Wrong destination: verify the deep link and route identifiers.

The Maestro MCP server is intentionally not used: it can target the wrong
simulator when multiple worktrees are running. The CLI honors `--device`.
