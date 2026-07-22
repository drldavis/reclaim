---
name: readability-review
description: Reviews nontrivial code changes from the caller inward for clear interfaces, coherent vocabulary, explicit data flow, and single responsibilities. Use once before handing completed implementation work back to the user, especially for hooks, stateful UI, API boundaries, refactors, or whenever readability, naming, code quality, or style matters.
---

# Readability Review

The goal is code a first-time maintainer can understand from the caller inward without tracing every function body.

## Required workflow

1. Read the full changed files and their immediate callers. Do not review only the diff hunks.
2. Start at the public interface:
   - List every exported value, hook return, component prop, and callback.
   - Remove anything the caller does not need.
   - Expose one canonical representation; keep derived adapters at the boundary that needs them.
3. Establish the vocabulary before judging individual names:
   - Identify each domain concept, scope, and representation.
   - Choose one term for each concept and use it consistently.
   - Use specific names at boundaries; short local names are fine only when context makes their meaning unmistakable.
4. Read complete statements as English sentences:
   - Flag statements that mix scopes or representations and force the reader to decode the transformation.
   - Split those transformations into named intermediate steps.
   - Do not approve a line merely because each identifier is defensible in isolation.
5. Check every changed function's responsibility:
   - Describe it in one short sentence without using “and.”
   - If that is difficult, split transport, state transitions, reconciliation, and presentation.
   - Do not hide the same complexity behind a better name or another file.
6. Trace state and data flow:
   - Identify the owner of each state transition.
   - Preserve stable identity across lifecycle changes.
   - Keep reconciliation out of rendering components.
   - Derive shared ordering or indexes once.
7. Check control flow and comments:
   - Prefer explicit branches and handlers over nested ternaries.
   - Name booleans for the decision they control.
   - Make state names precise.
   - Comments must explain a concrete invariant, timing constraint, or reason using unambiguous domain language.
8. Check asynchronous truth:
   - A secondary refresh failure must not overwrite a successful primary mutation.
   - Model uncertain network outcomes and retries explicitly.
9. Simulate a first-time reader:
   - Trace the primary use case from caller to leaf operation.
   - If two values or functions cannot be distinguished without opening their implementations, revise the interface.
   - Re-read the final code after refactoring; do not assume local fixes produced a coherent whole.

## Examples

Bad—the statement mixes job-scoped records, room reconciliation, and generic photos:

```ts
const photos = buildRoomPhotos(jobImageRecords, roomId, localPhotos);
```

Better—the scope and representation changes are explicit:

```ts
const roomImageRecords = jobImageRecords.filter((record) => record.roomId === roomId);
const roomPhotos = reconcileRoomPhotos(roomImageRecords, localRoomPhotos);
```

Bad—a hook exposes a canonical list and a derived copy:

```ts
return { photos, readyImages };
```

Better—return one model and adapt it at the consumer boundary:

```ts
return { roomPhotos };
```

## Completion gate

Run this review once at handoff, after implementation and automated checks. Do not report a nontrivial implementation as complete until the review has no unresolved readability findings. Do not rerun it solely because the work is being committed or pushed. Report that the review ran, along with any intentional tradeoffs. This review supplements tests and lint; passing automated checks does not satisfy it.
