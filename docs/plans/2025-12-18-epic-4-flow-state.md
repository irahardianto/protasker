# Implementation Plan - Epic 4: Flow State Interactions

**Source:** `docs/2025-11-25-epic.md`, `docs/2025-11-25-prd.md`
**Goal:** Implement "Speed of Thought" interactions: Global Command Palette, Keyboard Navigation, and Smart Input.
**Architecture:** Hexagonal (Ports & Adapters) enforced.
**Tech Stack:** Encore (Go), Vue 3, TypeScript, VueUse, Headless UI (or similar), PostgreSQL.

---

### Task 1: Global Command Palette (Cmd+K)

**Files:**
- Create: `apps/frontend/src/features/command/ui/CommandPalette.vue`
- Create: `apps/frontend/src/features/command/composables/useCommandRegistry.ts`
- Modify: `apps/frontend/src/App.vue` (Mount Palette)
- Test: `apps/frontend/src/features/command/ui/CommandPalette.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. Pressing `Cmd+K` (or `Ctrl+K`) opens the modal.
  2. Modal contains input and list of actions.
  3. Actions include: "Go to Work List", "Create New Task", "Toggle Dark Mode".
  4. Selecting action executes it and closes modal.

- **Functional Requirements**
  1. Use `@vueuse/core` `useMagicKeys`.
  2. Use Headless UI `Combobox` or similar for accessibility.

- **Test Coverage**
  - [Unit] `Cmd+K` sets `isOpen` to true.
  - [Unit] Search filters commands.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/command/ui/CommandPalette.spec.ts`
```typescript
import { mount } from '@vue/test-utils';
import CommandPalette from './CommandPalette.vue';
import { describe, it, expect } from 'vitest';

describe('CommandPalette', () => {
  it('is hidden by default', () => {
    const wrapper = mount(CommandPalette);
    expect(wrapper.find('div[role="dialog"]').exists()).toBe(false);
  });
});
```

**Step 2: Run test to verify it fails**

Run: `npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/frontend/src/features/command/ui/CommandPalette.vue`
```vue
<script setup lang="ts">
import { ref, watch } from 'vue';
import { useMagicKeys } from '@vueuse/core';

const isOpen = ref(false);
const keys = useMagicKeys();

watch(keys['Meta+K'], (v) => { if (v) isOpen.value = true; });
watch(keys['Ctrl+K'], (v) => { if (v) isOpen.value = true; });
</script>

<template>
  <div v-if="isOpen" role="dialog" class="fixed inset-0 z-50 bg-black/50">
    <div class="bg-white p-4 max-w-lg mx-auto mt-20 rounded">
      <input type="text" placeholder="Type a command..." autofocus />
      <!-- List items -->
    </div>
  </div>
</template>
```

**Step 4: Run test to verify it passes**

Run: `npm run test:unit`
Expected: PASS

---

### Task 2: Keyboard "Seek" Navigation (J/K)

**Files:**
- Create: `apps/frontend/src/features/task/composables/useKeyboardNavigation.ts`
- Modify: `apps/frontend/src/features/task/ui/TaskList.vue`
- Test: `apps/frontend/src/features/task/composables/useKeyboardNavigation.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. Pressing `j` moves selection down one task.
  2. Pressing `k` moves selection up one task.
  3. Selected task has visual indicator (ring/border).
  4. Pressing `Enter` on selected task opens Edit/Details.
  5. Pressing `Space` toggles completion.

- **Functional Requirements**
  1. Manage `selectedTaskId` state.
  2. Scroll into view if selected item is off-screen.

- **Test Coverage**
  - [Unit] `next()` increments index.
  - [Unit] `prev()` decrements index.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/task/composables/useKeyboardNavigation.spec.ts`
```typescript
import { useKeyboardNavigation } from './useKeyboardNavigation';
import { describe, it, expect, ref } from 'vitest';

describe('useKeyboardNavigation', () => {
  it('moves selection down', () => {
    const items = ref(['1', '2', '3']);
    const { selectedId, next } = useKeyboardNavigation(items);
    
    expect(selectedId.value).toBe(null);
    next();
    expect(selectedId.value).toBe('1');
    next();
    expect(selectedId.value).toBe('2');
  });
});
```

**Step 2: Run test to verify it fails**

Run: `npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/frontend/src/features/task/composables/useKeyboardNavigation.ts`
```typescript
import { ref, type Ref } from 'vue';

export function useKeyboardNavigation(itemIds: Ref<string[]>) {
  const selectedId = ref<string | null>(null);
  
  function next() {
    if (!itemIds.value.length) return;
    if (!selectedId.value) {
      selectedId.value = itemIds.value[0];
      return;
    }
    const idx = itemIds.value.indexOf(selectedId.value);
    if (idx < itemIds.value.length - 1) {
      selectedId.value = itemIds.value[idx + 1];
    }
  }
  // Implement prev...
  return { selectedId, next };
}
```

**Step 4: Run test to verify it passes**

Run: `npm run test:unit`
Expected: PASS

---

### Task 3: Smart Date Parsing

**Files:**
- Install: `chrono-node`
- Modify: `apps/frontend/src/features/task/ui/TaskInput.vue`
- Test: `apps/frontend/src/features/task/ui/TaskInput.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. Typing "tomorrow at 5pm" highlights the text.
  2. Submitting extracts the date and removes text from title.
  3. Task is saved with correct `due_date`.

- **Test Coverage**
  - [Unit] Input detects date string.
  - [Unit] Parsed date is correct ISO string.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/task/ui/TaskInput.spec.ts`
```typescript
// Test parsing logic
```

**Step 2: Run test to verify it fails**

Run: `npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

```bash
npm install chrono-node
```
*Import `chrono` in `TaskInput.vue`, parse `v-model` value on change/submit.*

**Step 4: Run test to verify it passes**

Run: `npm run test:unit`
Expected: PASS

---

### Task 4: Search Feature

**Files:**
- Modify: `apps/backend/task/domain/repository.go` (Add Search method)
- Modify: `apps/backend/task/adapters/postgres/repository.go`
- Modify: `apps/backend/task/adapters/api/api.go`
- Create: `apps/frontend/src/features/search/ui/SearchBar.vue`
- Test: `apps/backend/task/adapters/postgres/repository_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `GET /tasks/search?q=query` returns matching tasks.
  2. Search matches Title or Description (Case insensitive).
  3. Frontend SearchBar debounces input and shows results.

- **Test Coverage**
  - [Integration] Search finds task by substring.

**Step 1: Write the failing test**

File: `apps/backend/task/adapters/postgres/repository_test.go`
```go
// Test Search
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/task/...`
Expected: FAIL

**Step 3: Write minimal implementation**

*SQL:* `SELECT * FROM tasks WHERE user_id = $1 AND (title ILIKE $2 OR description ILIKE $2)`

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/task/...`
Expected: PASS
