# phooph-bench

Benchmark suite for thesis: "Does dynamic semantic memory (MCP) improve AI coding agent performance when Skills are already available?"

## Running a task

```bash
cd benchmark/tasks/T01_project_decision
go test ./...
```

## Experiment flow

For each task TXX:
1. `git reset --hard` (back to starter state)
2. **Run A** (Approach 1): Prime → write context to CLAUDE.md → new session → task → `go test`
3. `git reset --hard`
4. **Run B** (Approach 2): Prime → `memory_store` → new session → `/recap` → task → `go test`
5. Save result JSON to `benchmark/results/approach{1,2}/TXX.json`

## Result format

```json
{
  "task": "T01",
  "approach": 1,
  "date": "2026-06-20",
  "go_test_pass": false,
  "first_turn_pass": false,
  "turns_to_pass": 3,
  "correct_pattern_used": false,
  "notes": ""
}
```
