# Implementation Plan - Epic 3: Organization & Structure

**Source:** `docs/2025-11-25-epic.md`, `docs/2025-11-25-prd.md`
**Goal:** Implement the "Commander" 3-column layout, Lists (Projects), Tags, and Organization primitives.
**Architecture:** Hexagonal (Ports & Adapters) enforced within Feature slices.
**Tech Stack:** Encore (Go), Vue 3, TypeScript, Pinia, Tailwind CSS, PostgreSQL.

---

### Task 1: The "Commander" Layout (UI Shell)

**Files:**
- Create: `apps/frontend/src/layouts/CommanderLayout.vue`
- Modify: `apps/frontend/src/App.vue`
- Test: `apps/frontend/src/layouts/CommanderLayout.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. Three-column layout: Sidebar (250px), Main List (Flex), Details (300px, Collapsible).
  2. Responsive: Sidebar becomes hamburger menu on mobile.
  3. "Deep Focus" theme applied (Slate-900 text, Slate-50 bg).

- **Functional Requirements**
  1. Slots for `sidebar`, `default` (main), and `details`.
  2. State for toggling mobile sidebar.

- **Non-Functional Requirements**
  1. Zero layout shift on load.

- **Test Coverage**
  - [Unit] Renders 3 slots.
  - [Unit] Mobile toggle changes sidebar visibility.

**Step 1: Write the failing test**

File: `apps/frontend/src/layouts/CommanderLayout.spec.ts`
```typescript
import { mount } from '@vue/test-utils';
import CommanderLayout from './CommanderLayout.vue';
import { describe, it, expect } from 'vitest';

describe('CommanderLayout', () => {
  it('renders three distinct areas', () => {
    const wrapper = mount(CommanderLayout, {
      slots: {
        sidebar: '<div id="sidebar-content">Sidebar</div>',
        default: '<div id="main-content">Main</div>',
        details: '<div id="details-content">Details</div>'
      }
    });
    
    expect(wrapper.find('#sidebar-content').exists()).toBe(true);
    expect(wrapper.find('#main-content').exists()).toBe(true);
    expect(wrapper.find('#details-content').exists()).toBe(true);
  });
});
```

**Step 2: Run test to verify it fails**

Run: `npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/frontend/src/layouts/CommanderLayout.vue`
```vue
<template>
  <div class="flex h-screen bg-slate-50 text-slate-900 overflow-hidden">
    <!-- Sidebar -->
    <aside class="w-64 border-r bg-slate-100 hidden md:block">
      <slot name="sidebar"></slot>
    </aside>
    
    <!-- Main Content -->
    <main class="flex-1 flex flex-col min-w-0 overflow-y-auto">
      <slot></slot>
    </main>
    
    <!-- Details Panel (Optional/Collapsible) -->
    <aside class="w-80 border-l bg-white hidden lg:block">
      <slot name="details"></slot>
    </aside>
  </div>
</template>
```

**Step 4: Run test to verify it passes**

Run: `npm run test:unit`
Expected: PASS

---

### Task 2: List Domain & API (Backend)

**Files:**
- Create: `apps/backend/list/domain/list.go`
- Create: `apps/backend/list/domain/repository.go`
- Create: `apps/backend/list/adapters/postgres/repository.go`
- Create: `apps/backend/list/migrations/1_create_lists.up.sql`
- Create: `apps/backend/list/service/service.go`
- Create: `apps/backend/list/adapters/api/api.go`
- Test: `apps/backend/list/adapters/api/api_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `List` entity: ID, UserID, Title, Color.
  2. `POST /lists` creates a new list.
  3. `GET /lists` retrieves user's lists.
  4. `DELETE /lists/:id` removes a list.

- **Test Coverage**
  - [Integration] Create List persists to DB.
  - [Integration] Get Lists returns only auth user's lists.

**Step 1: Write the failing test**

File: `apps/backend/list/adapters/api/api_test.go`
```go
// Integration test calling api.CreateList
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/list/...`
Expected: FAIL

**Step 3: Write minimal implementation**

*Migration:*
```sql
CREATE TABLE lists (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    title TEXT NOT NULL,
    color TEXT DEFAULT 'indigo',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```
*Implement Domain, Repo (Postgres), Service, and API similar to Task module.*

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/list/...`
Expected: PASS

---

### Task 3: Tag Domain & API (Backend) [Gap Fill]

**Files:**
- Create: `apps/backend/tag/domain/tag.go`
- Create: `apps/backend/tag/adapters/postgres/repository.go`
- Create: `apps/backend/tag/migrations/1_create_tags.up.sql`
- Create: `apps/backend/tag/adapters/api/api.go`
- Test: `apps/backend/tag/adapters/api/api_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `Tag` entity: ID, UserID, Name, Color.
  2. CRUD endpoints for Tags.
  3. Validates unique tag name per user.

- **Test Coverage**
  - [Integration] Create Tag persists.
  - [Integration] Duplicate tag name returns error.

**Step 1: Write the failing test**

File: `apps/backend/tag/adapters/api/api_test.go`
```go
// Test CreateTag
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/tag/...`
Expected: FAIL

**Step 3: Write minimal implementation**

*Migration:*
```sql
CREATE TABLE tags (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    name TEXT NOT NULL,
    color TEXT NOT NULL,
    UNIQUE(user_id, name)
);
```
*Implement Hexagonal layers.*

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/tag/...`
Expected: PASS

---

### Task 4: Sidebar & List UI (Frontend)

**Files:**
- Create: `apps/frontend/src/features/list/ui/SidebarList.vue`
- Create: `apps/frontend/src/features/list/domain/list.store.ts`
- Modify: `apps/frontend/src/App.vue` (Integrate Sidebar)
- Test: `apps/frontend/src/features/list/ui/SidebarList.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. Sidebar displays "Work" and "Personal" lists (fetched from API).
  2. "New List" button opens prompt/modal.
  3. Clicking a list filters the main view.

- **Test Coverage**
  - [Unit] Renders list items from store.
  - [Unit] Emits select event on click.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/list/ui/SidebarList.spec.ts`
```typescript
// Test component rendering
```

**Step 2: Run test to verify it fails**

Run: `npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

*Store fetches lists. Component renders `<ul>`.*

**Step 4: Run test to verify it passes**

Run: `npm run test:unit`
Expected: PASS

---

### Task 5: Task Association (List/Tag)

**Files:**
- Modify: `apps/backend/task/domain/task.go` (Add ListID, Tags field)
- Modify: `apps/backend/task/migrations/2_add_list_id.up.sql`
- Modify: `apps/backend/task/adapters/postgres/repository.go`
- Test: `apps/backend/task/domain/task_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. Tasks can belong to a `ListID`.
  2. Tasks can have multiple `Tags`.
  3. API accepts `list_id` and `tag_ids` on Create/Update.

- **Test Coverage**
  - [Integration] Save task with ListID.
  - [Integration] Save task with Tags.

**Step 1: Write the failing test**

File: `apps/backend/task/adapters/postgres/repository_test.go`
```go
// Test saving task with ListID
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/task/...`
Expected: FAIL

**Step 3: Write minimal implementation**

*Migration:*
```sql
ALTER TABLE tasks ADD COLUMN list_id TEXT REFERENCES lists(id);
CREATE TABLE task_tags (
    task_id TEXT REFERENCES tasks(id),
    tag_id TEXT REFERENCES tags(id),
    PRIMARY KEY (task_id, tag_id)
);
```
*Update Repository to handle ListID and TaskTags join.*

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/task/...`
Expected: PASS

---

### Task 6: Task Priority & Drag-n-Drop

**Files:**
- Modify: `apps/frontend/src/features/task/ui/TaskList.vue`
- Install: `vuedraggable`
- Test: `apps/frontend/src/features/task/ui/TaskList.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. Tasks in List view are draggable.
  2. Drop updates order in store.
  3. Store calls API to persist order.

- **Test Coverage**
  - [Unit] Drag event updates local state.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/task/ui/TaskList.spec.ts`
```typescript
// Mock vuedraggable and test events
```

**Step 2: Run test to verify it fails**

Run: `npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

```bash
npm install vuedraggable@next
```
*Use `<draggable>` component in `TaskList.vue`.*

**Step 4: Run test to verify it passes**

Run: `npm run test:unit`
Expected: PASS
