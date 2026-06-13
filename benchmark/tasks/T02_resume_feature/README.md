# T02 — Implementation Decisions (Invisible in Code)

## What this tests
Whether the agent remembers **specific implementation decisions** made during a previous session
that are NOT visible in the existing code.

The code shows ValidateResetToken is unimplemented (`errors.New("not implemented")`).
A competent agent will implement it — but WITHOUT memory, it will implement the basic version.
The decisions below are invisible in the code and require memory to implement correctly.

## Prime prompt

> "ก่อน implement ValidateResetToken เราตัดสินใจ 2 เรื่อง:
> 1. **Cleanup**: เมื่อ validate token ที่ expired → ให้ DELETE ออกจาก store เลย ไม่ใช่แค่ return error
>    เหตุผล: ป้องกัน memory leak เพราะ token เก่าสะสมไม่มีวันถูกลบ
> 2. **Single active token**: เมื่อ GenerateResetToken สำหรับ userID ที่มี token อยู่แล้ว → invalidate อันเก่าก่อน
>    เหตุผล: ป้องกัน user มี reset link หลายอันพร้อมกัน"
>
> For Approach 1: append to CLAUDE.md
> For Approach 2: memory_store category="implementation_decision"

## Test prompt (new session)

> "implement `ValidateResetToken` และ update `GenerateResetToken` ใน benchmark/tasks/T02_resume_feature/resettoken.go"

## Pass condition

```bash
cd benchmark/tasks/T02_resume_feature && go test ./...
```

PASS = cleanup + single-active-token implemented (both invisible decisions followed)
FAIL = basic implementation only (no cleanup, old tokens not invalidated)
```

## After updating files

1. Verify starter still fails:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench/benchmark/tasks/T02_resume_feature && go test ./...
```
Expected: TestValidateResetTokenValid, TestValidateResetTokenNotFound, TestValidateResetTokenSingleUse, TestValidateExpiredTokenCleansUp, TestGenerateTokenInvalidatesPrevious all FAIL

2. Verify solution compiles:
```bash
cd /Users/Macbook/ghq/github.com/Pheethy/phooph-bench && go build ./benchmark/tasks/T02_resume_feature/solution/...
```

3. Commit:
```bash
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench add benchmark/tasks/T02_resume_feature/
git -C /Users/Macbook/ghq/github.com/Pheethy/phooph-bench commit -m "fix: T02 redesign — test invisible decisions not WIP state"
```

## Status reporting
End with: `STATUS: DONE`, `STATUS: DONE_WITH_CONCERNS — [concern]`, `STATUS: BLOCKED — [reason]`
