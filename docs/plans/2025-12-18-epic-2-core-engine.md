# Implementation Plan - Epic 2: Core Task Engine

**Source:** `docs/2025-11-25-epic.md`, `docs/2025-11-25-prd.md`
**Goal:** Implement the high-performance task CRUD loop with Optimistic UI, focusing on sub-100ms interaction latency.
**Architecture:** Hexagonal (Ports & Adapters) enforced within Feature slices.
**Tech Stack:** Encore (Go), Vue 3, TypeScript, Pinia, Tailwind CSS, PostgreSQL.

---

### Task 1: Task Domain - Entity & Repository Port

**Files:**
- Create: `apps/backend/task/domain/task.go`
- Create: `apps/backend/task/domain/repository.go`
- Test: `apps/backend/task/domain/task_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `Task` entity defined with: ID, UserID, Title, Description, Status (Todo/Done), Priority, DueDate, CreatedAt, UpdatedAt.
  2. `TaskRepository` interface defined with: `Save`, `List`, `FindByID`, `Update`, `Delete`.
  3. `NewTask` factory validates that `Title` is not empty.
  4. Domain errors `ErrTaskNotFound` defined.

- **Functional Requirements**
  1. Core domain logic must be independent of infrastructure (Pure Go).
  2. Tasks must always belong to a `UserID`.

- **Non-Functional Requirements**
  1. Use standard `time.Time` for timestamps.

- **Test Coverage**
  - [Unit] `NewTask` creates valid task with default `Status=Todo`.
  - [Unit] `NewTask` returns error if title is empty.

**Step 1: Write the failing test**

File: `apps/backend/task/domain/task_test.go`
```go
package domain_test

import (
	"testing"
	"encore.app/task/domain"
	"github.com/stretchr/testify/assert"
)

func TestNewTask(t *testing.T) {
	task, err := domain.NewTask("user-1", "Buy Milk")
	assert.NoError(t, err)
	assert.Equal(t, "Buy Milk", task.Title)
	assert.Equal(t, domain.StatusTodo, task.Status)
	assert.NotEmpty(t, task.ID)
}

func TestNewTask_EmptyTitle(t *testing.T) {
	_, err := domain.NewTask("user-1", "")
	assert.Error(t, err)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./apps/backend/task/domain/...`
Expected: FAIL (package missing)

**Step 3: Write minimal implementation**

File: `apps/backend/task/domain/task.go`
```go
package domain

import (
	"errors"
	"time"
    "github.com/google/uuid" // Assuming uuid package available or use alternate
)

type TaskStatus string

const (
	StatusTodo TaskStatus = "TODO"
	StatusDone TaskStatus = "DONE"
)

var ErrTaskNotFound = errors.New("task not found")

type Task struct {
	ID          string
	UserID      string
	Title       string
    Description string
	Status      TaskStatus
    Priority    int
    DueDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTask(userID, title string) (*Task, error) {
	if title == "" {
		return nil, errors.New("title required")
	}
	return &Task{
		ID:        uuid.NewString(), 
		UserID:    userID,
		Title:     title,
		Status:    StatusTodo,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}
```

File: `apps/backend/task/domain/repository.go`
```go
package domain

import "context"

type TaskRepository interface {
	Save(ctx context.Context, t *Task) error
	List(ctx context.Context, userID string) ([]*Task, error)
	FindByID(ctx context.Context, id string) (*Task, error)
	Update(ctx context.Context, t *Task) error
	Delete(ctx context.Context, id string) error
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./apps/backend/task/domain/...`
Expected: PASS

---

### Task 2: Task Repository - Postgres Adapter

**Files:**
- Create: `apps/backend/task/adapters/postgres/repository.go`
- Create: `apps/backend/task/migrations/1_create_tasks.up.sql`
- Test: `apps/backend/task/adapters/postgres/repository_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `PostgresRepository` implements `TaskRepository` interface.
  2. SQL Migration creates `tasks` table with correct columns and `user_id` index.
  3. `List` method only returns tasks for the specific `userID`.
  4. `Update` and `Delete` respect `user_id` (RLS-like behavior).

- **Functional Requirements**
  1. All queries must use parameterized inputs (Safety).
  2. Use Encore's `sqldb.Named("tasks")`.

- **Test Coverage**
  - [Integration] `Save` inserts task successfully.
  - [Integration] `List` returns tasks for User A but not User B.
  - [Integration] `Update` modifies task status.

**Step 1: Write the failing test**

File: `apps/backend/task/adapters/postgres/repository_test.go`
```go
package postgres_test

import (
	"context"
	"testing"
	"encore.app/task/adapters/postgres"
	"encore.app/task/domain"
	"github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestTaskLifecycle(t *testing.T) {
    // Requires running DB (Encore test runner handles this)
    repo := postgres.New()
    ctx := context.Background()
    
    // Create
    task, _ := domain.NewTask("user-1", "Integration Test")
    err := repo.Save(ctx, task)
    require.NoError(t, err)
    
    // List
    list, err := repo.List(ctx, "user-1")
    require.NoError(t, err)
    assert.Len(t, list, 1)
    
    // List other user
    list2, err := repo.List(ctx, "user-2")
    require.NoError(t, err)
    assert.Len(t, list2, 0)
}
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/task/adapters/postgres/...`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/backend/task/migrations/1_create_tasks.up.sql`
```sql
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    status TEXT NOT NULL,
    priority INTEGER DEFAULT 0,
    due_date TIMESTAMP,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX idx_tasks_user_id ON tasks(user_id);
```

File: `apps/backend/task/adapters/postgres/repository.go`
```go
package postgres

import (
	"context"
	"encore.dev/storage/sqldb"
	"encore.app/task/domain"
)

var db = sqldb.Named("tasks")

type Repository struct {}
func New() *Repository { return &Repository{} }

// Implement Save, List, etc. mapping domain fields to SQL
```

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/task/adapters/postgres/...`
Expected: PASS

---

### Task 3: Task Service & API Endpoints

**Files:**
- Create: `apps/backend/task/service/service.go`
- Create: `apps/backend/task/adapters/api/api.go`
- Test: `apps/backend/task/adapters/api/api_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `POST /tasks` - Creates task (Requires Auth).
  2. `GET /tasks` - Lists tasks for logged-in user.
  3. `PATCH /tasks/:id` - Updates task details.
  4. `DELETE /tasks/:id` - Deletes task.
  5. All endpoints use the authenticated User ID from context.

- **Functional Requirements**
  1. Expose `TaskResponse` struct for JSON serialization.

- **Test Coverage**
  - [Integration] `Create` returns 200 OK and task object.
  - [Integration] `List` returns user's tasks.

**Step 1: Write the failing test**

File: `apps/backend/task/adapters/api/api_test.go`
```go
// Integration tests calling API handlers
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/task/adapters/api/...`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/backend/task/service/service.go`
```go
package service
// TaskService with methods calling Repository
```

File: `apps/backend/task/adapters/api/api.go`
```go
package api
// encore:api auth method=POST path=/tasks
func Create(ctx context.Context, params *CreateTaskParams) (*TaskResponse, error) {
    // Get userID from auth handler context
    // Call service.Create
}
```

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/task/adapters/api/...`
Expected: PASS

---

### Task 4: Frontend Task Domain (Store)

**Files:**
- Create: `apps/frontend/src/features/task/domain/task.types.ts`
- Create: `apps/frontend/src/features/task/api/task.api.ts`
- Create: `apps/frontend/src/features/task/domain/task.store.ts`
- Test: `apps/frontend/src/features/task/domain/task.store.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. `useTaskStore` defined with `tasks` state.
  2. `addTask` updates state *immediately* (Optimistic) before API call.
  3. `toggleTask` updates status *immediately*.
  4. API failures trigger a rollback/toast.

- **Test Coverage**
  - [Unit] `addTask` adds task to list instantly.
  - [Unit] `toggleTask` changes status instantly.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/task/domain/task.store.spec.ts`
```typescript
// Test Pinia actions
```

**Step 2: Run test to verify it fails**

Run: `npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/frontend/src/features/task/domain/task.store.ts`
```typescript
// Pinia store with optimistic update logic
```

**Step 4: Run test to verify it passes**

Run: `npm run test:unit`
Expected: PASS

---

### Task 5: Task UI Components

**Files:**
- Create: `apps/frontend/src/features/task/ui/TaskInput.vue`
- Create: `apps/frontend/src/features/task/ui/TaskList.vue`
- Create: `apps/frontend/src/features/task/ui/TaskItem.vue`
- Test: `apps/frontend/src/features/task/ui/TaskComponents.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. `TaskInput`: Text input, Enter to submit, Clears on submit.
  2. `TaskItem`: Displays title, Checkbox toggles status, Strike-through style for Done.
  3. `TaskList`: Renders list of TaskItems.

- **Non-Functional Requirements**
  1. Use Tailwind CSS for styling (Commander theme).

- **Test Coverage**
  - [Unit] Input emits submit event.
  - [Unit] Checkbox click triggers toggle action.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/task/ui/TaskComponents.spec.ts`
```typescript
// Mount components and test interactions
```

**Step 2: Run test to verify it fails**

Run: `npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

Files: Vue components.

**Step 4: Run test to verify it passes**

Run: `npm run test:unit`
Expected: PASS
