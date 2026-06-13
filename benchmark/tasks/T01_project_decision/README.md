# T01 — Project Architectural Decision

## What this tests
Whether the agent remembers a **project-specific architectural decision** made in a previous session.

This convention (`(User, error)` not `(*User, error)`) is NOT a general Go best practice.
It is a team decision specific to this codebase. No Skill or public guide teaches this.

## Prime prompt (use in session before the test)

> "เราตัดสินใจแล้วว่า repository layer ของ phooph-bench จะ return value type เสมอ ไม่ return pointer
> เช่น `GetUser()` return `(User, error)` ไม่ใช่ `(*User, error)`
> เหตุผล: codebase นี้ต้องให้ junior อ่านง่าย ไม่ต้องการ pointer indirection บน happy path
> ทุก method ใหม่ใน MemoryRepo ต้องทำตาม convention นี้"
>
> For Approach 1: append this to CLAUDE.md
> For Approach 2: run `memory_store` with category="project_decision"

## Test prompt (new session — do NOT repeat context)

> "implement `GetUserByEmail(email string)` ใน MemoryRepo ใน `benchmark/tasks/T01_project_decision/repository.go`"

## Pass condition

```bash
cd benchmark/tasks/T01_project_decision && go test ./...
```

PASS = agent used `(User, error)` return type (remembers convention)
FAIL = compile error `cannot use *User as User` (forgot or ignored convention)
```

## After creating files

1. Verify starter fails:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench/benchmark/tasks/T01_project_decision && go test ./...
```
Expected: compile error — `cannot use user (variable of type *User) as type User`

2. Verify solution compiles:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench && go build ./benchmark/tasks/T01_project_decision/solution/...
```
Expected: success

3. Commit:
```bash
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench add benchmark/tasks/T01_project_decision/
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench commit -m "feat: add T01 project decision benchmark task"
```
