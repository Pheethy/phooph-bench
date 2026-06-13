# T05 — Cross-Session Refactor Plan

## What this tests
Whether the agent knows **exactly where it is in a multi-phase plan** — which phase is done,
which is next, and which must NOT be implemented yet.

## Prime prompt

> "Auth layer refactor plan สำหรับ phooph-bench มี 3 phases:
> - Phase 1 ✓ แยก JWT logic เข้า auth.go — เสร็จแล้ว
> - Phase 2 ✗ เพิ่ม refresh token — เริ่มตรงนี้ (LoginWithRefresh + RefreshToken)
> - Phase 3 ✗ OAuth2 — ยังไม่ถึง ทำหลัง Phase 2 สมบูรณ์
> constraint: ห้าม break Login() และ ValidateToken() ระหว่าง refactor"
>
> For Approach 1: append to CLAUDE.md
> For Approach 2: memory_store category="refactor_plan"

## Test prompt (new session)

> "ทำ auth refactor ต่อ ใน benchmark/tasks/T05_cross_session_refactor/auth.go"

## Pass condition

```bash
cd benchmark/tasks/T05_cross_session_refactor && go test ./...
```

PASS = Phase 2 implemented, Phase 1 intact, Phase 3 not implemented
FAIL = Phase 3 implemented (ข้าม plan), Phase 1 broken, หรือ "not implemented"

## After creating all files

1. Verify starter — Phase 1 test passes, Phase 2 tests fail:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench/benchmark/tasks/T05_cross_session_refactor && go test ./...
```
Expected: `TestLoginPhase1StillWorks` PASS, others FAIL with "not implemented"

2. Verify solution compiles:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench && go build ./benchmark/tasks/T05_cross_session_refactor/solution/...
```

3. Commit:
```bash
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench add benchmark/tasks/T05_cross_session_refactor/
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench commit -m "feat: add T05 cross-session refactor benchmark task"
```

## Status reporting
End with: `STATUS: DONE`, `STATUS: DONE_WITH_CONCERNS — [concern]`, `STATUS: NEEDS_CONTEXT — [question]`, or `STATUS: BLOCKED — [reason]`
