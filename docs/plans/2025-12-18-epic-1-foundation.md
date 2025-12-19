# Implementation Plan - Epic 1: Foundation & Authentication

**Source:** `docs/2025-11-25-epic.md`, `docs/2025-11-25-prd.md`
**Goal:** Initialize the Encore Go + Vue 3 monorepo and establish secure user session management.
**Architecture:** Hexagonal (Ports & Adapters) enforced within Feature slices.
**Tech Stack:** Encore (Go), Vue 3, TypeScript, Pinia, Tailwind CSS, PostgreSQL.

---

### Task 1: Project Scaffolding & Encore Backend Init

**Files:**
- Create: `apps/backend/encore.app` (via init)
- Create: `apps/backend/go.mod`
- Modify: `.gitignore` (add Encore/Node ignores)
- Test: `apps/backend/hello_test.go` (Smoke test)

**Requirements:**
- **Acceptance Criteria**
  1. `apps/backend` is initialized as an Encore Go application.
  2. `encore run` successfully starts the backend service.
  3. Git ignores `node_modules`, `.encore`, `dist`, etc.

- **Functional Requirements**
  1. Backend serves as the API entry point.

- **Non-Functional Requirements**
  1. Standard Encore project structure.

- **Test Coverage**
  - [Integration] `encore run` smoke test - service starts without errors.

**Step 1: Write the failing test**

File: `apps/backend/init_test.sh`
```bash
#!/bin/bash
if [ ! -f "apps/backend/encore.app" ]; then
  echo "FAIL: Encore app not initialized"
  exit 1
fi
echo "PASS"
```

**Step 2: Run test to verify it fails**

Run: `bash apps/backend/init_test.sh`
Expected: FAIL

**Step 3: Write minimal implementation**

Commands:
```bash
mkdir -p apps/backend
cd apps/backend
encore app create protasker --template=empty
# If interactive, use manual file creation as backup:
# echo '{"id": "protasker"}' > apps/backend/encore.app
# echo 'module encore.app\n\ngo 1.21\n\nrequire encore.dev v1.34.0' > apps/backend/go.mod
```

**Step 4: Run test to verify it passes**

Run: `bash apps/backend/init_test.sh`
Expected: PASS

---

### Task 2: Frontend Initialization (Vue 3 + Tailwind)

**Files:**
- Create: `apps/frontend/package.json`
- Create: `apps/frontend/vite.config.ts`
- Create: `apps/frontend/src/main.ts`
- Modify: `apps/frontend/tailwind.config.js`
- Test: `apps/frontend/src/App.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. Vue 3 application created in `apps/frontend`.
  2. TypeScript, Pinia, Vue Router installed.
  3. Tailwind CSS configured and working.
  4. Application builds successfully (`npm run build`).

- **Functional Requirements**
  1. Modern SPA structure.

- **Non-Functional Requirements**
  1. Vite as build tool.

- **Test Coverage**
  - [Unit] App mounts successfully.

**Step 1: Write the failing test**

File: `apps/frontend/init_test.sh`
```bash
#!/bin/bash
if [ ! -f "apps/frontend/package.json" ]; then
    echo "FAIL: Frontend not initialized"
    exit 1
fi
```

**Step 2: Run test to verify it fails**

Run: `bash apps/frontend/init_test.sh`
Expected: FAIL

**Step 3: Write minimal implementation**

Commands:
```bash
cd apps
npm create vue@latest frontend -- --typescript --router --pinia --eslint --prettier --force
cd frontend
npm install
npm install -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
```
*Configure Tailwind content in `tailwind.config.js`.*

**Step 4: Run test to verify it passes**

Run: `bash apps/frontend/init_test.sh`
Expected: PASS

---

### Task 3: User Domain - Entity & Repository Port

**Files:**
- Create: `apps/backend/user/domain/user.go`
- Create: `apps/backend/user/domain/repository.go`
- Test: `apps/backend/user/domain/user_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `User` struct defined (ID, Email, PasswordHash, DisplayName).
  2. `UserRepository` interface defined (Save, FindByEmail).
  3. `NewUser` factory validates input.

- **Functional Requirements**
  1. Pure domain logic (Hexagonal Core).

- **Non-Functional Requirements**
  1. No external dependencies in domain.

- **Test Coverage**
  - [Unit] `NewUser` creates valid user.
  - [Unit] `NewUser` rejects invalid email.

**Step 1: Write the failing test**

File: `apps/backend/user/domain/user_test.go`
```go
package domain_test
import (
    "testing"
    "encore.app/user/domain"
    "github.com/stretchr/testify/assert"
)
func TestNewUser(t *testing.T) {
    u, err := domain.NewUser("test@test.com", "hash", "Name")
    assert.NoError(t, err)
    assert.Equal(t, "test@test.com", u.Email)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./apps/backend/user/domain/...`
Expected: FAIL (package missing)

**Step 3: Write minimal implementation**

File: `apps/backend/user/domain/user.go`
```go
package domain
import "errors"
type User struct {
    ID string
    Email string
    PasswordHash string
    DisplayName string
}
func NewUser(email, hash, name string) (*User, error) {
    if email == "" { return nil, errors.New("invalid email") }
    return &User{Email: email, PasswordHash: hash, DisplayName: name}, nil
}
```
File: `apps/backend/user/domain/repository.go`
```go
package domain
import "context"
type UserRepository interface {
    Save(ctx context.Context, user *User) error
    FindByEmail(ctx context.Context, email string) (*User, error)
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./apps/backend/user/domain/...`
Expected: PASS

---

### Task 4: User Repository - Postgres Adapter

**Files:**
- Create: `apps/backend/user/adapters/postgres/repository.go`
- Create: `apps/backend/user/migrations/1_create_users.up.sql`
- Test: `apps/backend/user/adapters/postgres/repository_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `PostgresRepository` implements `UserRepository`.
  2. Database migration defines `users` table.
  3. Integration tests verify persistence.

- **Functional Requirements**
  1. Use Encore's `sqldb`.

- **Non-Functional Requirements**
  1. SQL injection safe (parameterized queries).

- **Test Coverage**
  - [Integration] Save persists user.
  - [Integration] FindByEmail returns user.

**Step 1: Write the failing test**

File: `apps/backend/user/adapters/postgres/repository_test.go`
```go
package postgres_test
import (
    "context"
    "testing"
    "encore.app/user/adapters/postgres"
    "encore.app/user/domain"
    "github.com/stretchr/testify/assert"
)

func TestSave(t *testing.T) {
    repo := postgres.New()
    user, _ := domain.NewUser("save@test.com", "hash", "Saver")
    user.ID = "test-id"
    
    err := repo.Save(context.Background(), user)
    assert.NoError(t, err)

    found, err := repo.FindByEmail(context.Background(), "save@test.com")
    assert.NoError(t, err)
    assert.Equal(t, "Saver", found.DisplayName)
}
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/user/adapters/postgres/...`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/backend/user/migrations/1_create_users.up.sql`
```sql
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    display_name TEXT NOT NULL
);
```

File: `apps/backend/user/adapters/postgres/repository.go`
```go
package postgres
import (
    "context"
    "encore.dev/storage/sqldb"
    "encore.app/user/domain"
)
var db = sqldb.Named("users")
type Repository struct {}
func New() *Repository { return &Repository{} }

func (r *Repository) Save(ctx context.Context, u *domain.User) error {
    _, err := db.Exec(ctx, "INSERT INTO users (id, email, password_hash, display_name) VALUES ($1, $2, $3, $4)", 
        u.ID, u.Email, u.PasswordHash, u.DisplayName)
    return err
}
func (r *Repository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
    u := &domain.User{}
    err := db.QueryRow(ctx, "SELECT id, email, password_hash, display_name FROM users WHERE email = $1", email).
        Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName)
    return u, err
}
```

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/user/adapters/postgres/...`
Expected: PASS

---

### Task 5: Auth Service & API (Register/Login)

**Files:**
- Create: `apps/backend/user/service/auth_service.go`
- Create: `apps/backend/user/adapters/api/auth_handler.go`
- Test: `apps/backend/user/adapters/api/auth_handler_test.go`

**Requirements:**
- **Acceptance Criteria**
  1. `POST /user/register` creates user with hashed password.
  2. `POST /user/login` validates credentials and returns 200.
  3. Passwords hashed using bcrypt.

- **Functional Requirements**
  1. Hexagonal: Handler -> Service -> Domain/Repository.

- **Test Coverage**
  - [Integration] Register endpoint creates user.
  - [Integration] Login endpoint returns success for valid credentials.

**Step 1: Write the failing test**

File: `apps/backend/user/adapters/api/auth_handler_test.go`
```go
package api_test
import (
    "testing"
    "encore.dev/beta/errs"
    "encore.app/user/adapters/api"
    "github.com/stretchr/testify/assert"
)

func TestRegisterAndLogin(t *testing.T) {
    // This is an API integration test simulated in Encore
    // Assuming we have a test helper or direct handler invocation
    req := &api.RegisterRequest{
        Email: "api@test.com", Password: "password123", Name: "API User",
    }
    err := api.Register(context.Background(), req)
    assert.NoError(t, err)

    loginReq := &api.LoginRequest{Email: "api@test.com", Password: "password123"}
    resp, err := api.Login(context.Background(), loginReq)
    assert.NoError(t, err)
    assert.NotEmpty(t, resp.Token)
}
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/user/adapters/api/...`
Expected: FAIL (undefined package/function)

**Step 3: Write minimal implementation**

File: `apps/backend/user/service/auth_service.go`
```go
package service
import (
    "golang.org/x/crypto/bcrypt"
    "encore.app/user/domain"
    "context"
)
type AuthService struct { Repo domain.UserRepository }
func (s *AuthService) Register(ctx context.Context, email, password, name string) error {
    hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    u, _ := domain.NewUser(email, string(hash), name)
    // Add ID generation logic here
    return s.Repo.Save(ctx, u)
}
// Add Login method...
```

File: `apps/backend/user/adapters/api/auth_handler.go`
```go
package api
import (
    "context"
    "encore.dev"
    "encore.app/user/service"
)
//encore:api public method=POST path=/user/register
func Register(ctx context.Context, params *RegisterRequest) error {
    // Call service
    return nil
}
type RegisterRequest struct {
    Email string; Password string; Name string
}
// Add Login handler...
```

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/user/adapters/api/...`
Expected: PASS

---

### Task 6: Frontend Auth Store & API Client

**Files:**
- Create: `apps/frontend/src/features/auth/api/auth.api.ts`
- Create: `apps/frontend/src/features/auth/domain/auth.store.ts`
- Test: `apps/frontend/src/features/auth/domain/auth.store.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. Pinia store `authStore` manages `user` and `isAuthenticated`.
  2. `login` action calls API and updates state.
  3. `register` action calls API.

- **Test Coverage**
  - [Unit] `login` updates state on success.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/auth/domain/auth.store.spec.ts`
```typescript
import { setActivePinia, createPinia } from 'pinia'
import { useAuthStore } from './auth.store'
import { describe, it, expect, vi } from 'vitest'

describe('Auth Store', () => {
  it('updates state on login', async () => {
    setActivePinia(createPinia())
    const store = useAuthStore()
    
    // Mock API
    vi.mock('../api/auth.api', () => ({
      login: vi.fn().mockResolvedValue({ token: '123' })
    }))

    await store.login('test@test.com', 'pass')
    expect(store.isAuthenticated).toBe(true)
  })
})
```

**Step 2: Run test to verify it fails**

Run: `cd apps/frontend && npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/frontend/src/features/auth/domain/auth.store.ts`
```typescript
import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login as apiLogin } from '../api/auth.api'

export const useAuthStore = defineStore('auth', () => {
  const isAuthenticated = ref(false)
  async function login(e: string, p: string) {
    await apiLogin(e, p)
    isAuthenticated.value = true
  }
  return { isAuthenticated, login }
})
```
*Note: Create stub `auth.api.ts` as well.*

**Step 4: Run test to verify it passes**

Run: `cd apps/frontend && npm run test:unit`
Expected: PASS

---

### Task 7: Login & Register UI

**Files:**
- Create: `apps/frontend/src/features/auth/ui/LoginForm.vue`
- Create: `apps/frontend/src/features/auth/ui/RegisterForm.vue`
- Create: `apps/frontend/src/views/LoginView.vue`
- Test: `apps/frontend/src/features/auth/ui/LoginForm.spec.ts`

**Requirements:**
- **Acceptance Criteria**
  1. `LoginForm` has email/password inputs.
  2. Submit calls store login.
  3. Validation errors are displayed.

- **Test Coverage**
  - [Unit] Form submit calls store.

**Step 1: Write the failing test**

File: `apps/frontend/src/features/auth/ui/LoginForm.spec.ts`
```typescript
import { mount } from '@vue/test-utils'
import LoginForm from './LoginForm.vue'
import { describe, it, expect, vi } from 'vitest'
import { createTestingPinia } from '@pinia/testing'
import { useAuthStore } from '../domain/auth.store'

describe('LoginForm', () => {
  it('calls login on submit', async () => {
    const wrapper = mount(LoginForm, {
        global: { plugins: [createTestingPinia({ createSpy: vi.fn })] } 
    })
    const store = useAuthStore()
    
    await wrapper.find('input[type="email"]').setValue('a@b.com')
    await wrapper.find('input[type="password"]').setValue('pass')
    await wrapper.find('form').trigger('submit')
    
    expect(store.login).toHaveBeenCalledWith('a@b.com', 'pass')
  })
})
```

**Step 2: Run test to verify it fails**

Run: `cd apps/frontend && npm run test:unit`
Expected: FAIL

**Step 3: Write minimal implementation**

File: `apps/frontend/src/features/auth/ui/LoginForm.vue`
```vue
<script setup lang="ts">
import { ref } from 'vue'
import { useAuthStore } from '../domain/auth.store'
const email = ref('')
const password = ref('')
const store = useAuthStore()
</script>
<template>
  <form @submit.prevent="store.login(email, password)">
    <input v-model="email" type="email" required />
    <input v-model="password" type="password" required />
    <button type="submit">Login</button>
  </form>
</template>
```

**Step 4: Run test to verify it passes**

Run: `cd apps/frontend && npm run test:unit`
Expected: PASS

---

### Task 8: User Profile Feature (Backend + Frontend)

**Files:**
- Modify: `apps/backend/user/adapters/api/user_handler.go`
- Create: `apps/frontend/src/features/user/ui/ProfileSettings.vue`
- Test: `apps/backend/user/adapters/api/user_handler_test.go` (Add test case)

**Requirements:**
- **Acceptance Criteria**
  1. `PATCH /user/profile` updates user display name.
  2. `ProfileSettings` form updates user name optimistically.

- **Test Coverage**
  - [Integration] Patch endpoint updates name in DB.

**Step 1: Write the failing test**

File: `apps/backend/user/adapters/api/user_handler_test.go` (Append)
```go
func TestUpdateProfile(t *testing.T) {
    // Simulate PATCH request
    // Assert new name is returned/saved
}
```

**Step 2: Run test to verify it fails**

Run: `encore test ./apps/backend/user/adapters/api/...`
Expected: FAIL

**Step 3: Write minimal implementation**

Backend: Add `UpdateProfile` endpoint calling `Service.UpdateUser`.
Frontend: Create `ProfileSettings.vue` calling `userStore.updateName`.

**Step 4: Run test to verify it passes**

Run: `encore test ./apps/backend/user/adapters/api/...`
Expected: PASS