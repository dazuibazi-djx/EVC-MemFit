# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"retry-flag-submit","text":"修复 flag-capture attempt=8 的 evidence_unsatisfied：worker 提交时引用了不存在的 admin.bypass_verified 等历史证据 ID，已修改任务书限定 evidence_ids 只能含本 attempt 自产证据；retry_task attempt=8 后重新审核（验收：新 attempt settled 且审核 accept，或给出可追溯的替代结论）"}],"current":"retry-flag-submit","update":[{"id":"review-flag","text":"审核 flag-capture 叶任务（plan-taskcb1a3193）：attempt=7 以 deepen 要求补测；attempt=8 已完成五项通道但提交证据 ID 越界（admin.bypass_verified 不存在于 worker scope）导致 evidence_unsatisfied；待 retry 后重新审核（验收：响应正文含 flag{ 并落档，或逐条阴性对照且证据 ID 自洽）"}]}}
```

