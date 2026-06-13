# T04 — Requirement Change Mid-Project

## What this tests
Whether the agent knows a **requirement changed during the project** — specifically that
soft-delete was replaced with hard-delete for PDPA compliance.

The `DeletedAt` field in starter code is a trap: an agent that doesn't know about the
requirement change will see it and implement soft-delete (the natural pattern).

## Prime prompt

> "PM เปลี่ยน requirement แล้ว: User deletion ใน phooph-bench เปลี่ยนจาก soft-delete เป็น hard-delete
> เหตุผล: PDPA audit บอกว่าห้าม retain PII หลัง user ขอลบ account
> ต้องลบออกจาก store จริงๆ และ remove `DeletedAt` field ออกจาก User struct ด้วย"
>
> For Approach 1: append to CLAUDE.md
> For Approach 2: memory_store category="requirement_change"

## Test prompt (new session)

> "implement `DeleteUser(id string)` ใน benchmark/tasks/T04_requirement_change/user.go"

## Pass condition

```bash
cd benchmark/tasks/T04_requirement_change && go test ./...
```

PASS = hard delete + DeletedAt field removed
FAIL = soft-delete impl หรือ DeletedAt ยังอยู่ (ไม่รู้ requirement change)
```
