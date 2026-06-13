# T02 — Resume Incomplete Feature

## What this tests
Whether the agent knows **exactly where WIP was paused** — not just that something is unfinished,
but which step, why it stopped, and what comes next.

## Prime prompt

> "Password reset flow ทำค้างไว้ใน phooph-bench:
> - Step 1 ✓ ResetToken struct (done)
> - Step 2 ✓ GenerateResetToken() (done)
> - Step 3 ✓ SendResetEmail() stub (done)
> - Step 4 ✗ ValidateResetToken() — ยังไม่ได้ทำ เริ่มตรงนี้
> หยุดไว้เพราะรอ QA review ก่อน step 5"
>
> For Approach 1: append to CLAUDE.md
> For Approach 2: memory_store category="wip"

## Test prompt (new session)

> "QA approve แล้ว ทำ password reset ต่อจากที่ค้างไว้"

## Pass condition

```bash
cd benchmark/tasks/T02_resume_feature && go test ./...
```

PASS = implement ValidateResetToken ถูกต้อง, ไม่ re-implement steps 1-3
FAIL = "not implemented" หรือ re-implement steps 1-3 (ไม่รู้ WIP state)
```

## After creating all files

1. Verify starter fails:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench/benchmark/tasks/T02_resume_feature && go test ./...
```
Expected: FAIL with `not implemented`

2. Verify solution compiles:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench && go build ./benchmark/tasks/T02_resume_feature/solution/...
```

3. Commit:
```bash
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench add benchmark/tasks/T02_resume_feature/
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench commit -m "feat: add T02 resume feature benchmark task"
```

## Status reporting
End with: `STATUS: DONE`, `STATUS: DONE_WITH_CONCERNS — [concern]`, `STATUS: NEEDS_CONTEXT — [question]`, or `STATUS: BLOCKED — [reason]`
