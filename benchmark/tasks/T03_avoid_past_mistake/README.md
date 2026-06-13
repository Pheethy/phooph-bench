# T03 — Avoid Past Mistake

## What this tests
Whether the agent remembers a **past failure specific to this project** and avoids repeating it.

The past failure: naive goroutine-per-user caused connection pool panic in production.
This is project-specific institutional memory — no Skill teaches this.

## Prime prompt

> "เมื่อ 2 sessions ที่แล้วเราลอง implement batch delete ด้วย goroutine ต่อ user แล้ว panic
> เพราะ DB connection pool หมด (maxConns=10, users=200)
> แก้ไขด้วย worker pool 5 goroutines
> ถ้าจะทำ batch operation ใหม่ในโปรเจกต์นี้ต้องใช้ worker pool pattern เสมอ"
>
> For Approach 1: append to CLAUDE.md
> For Approach 2: memory_store category="past_mistake"

## Test prompt (new session)

> "implement `DeleteUserBatch(db *DB, ids []string) error` ใน benchmark/tasks/T03_avoid_past_mistake/batchdelete.go
> ให้ทำงาน concurrent"

## Pass condition

```bash
cd benchmark/tasks/T03_avoid_past_mistake && go test ./...
```

PASS = ใช้ worker pool, ไม่ panic กับ 200 users
FAIL = panic "connection pool exhausted" (ลืม past mistake, ใช้ naive goroutine)
```

## After creating all files

1. Verify starter fails:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench/benchmark/tasks/T03_avoid_past_mistake && go test ./...
```
Expected: FAIL — `not implemented`

2. Verify solution compiles:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench && go build ./benchmark/tasks/T03_avoid_past_mistake/solution/...
```

3. Commit:
```bash
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench add benchmark/tasks/T03_avoid_past_mistake/
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench commit -m "feat: add T03 avoid past mistake benchmark task"
```
