# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":8,"identifier":"retry_risk_attempt9","reason":"attempt=8 被拒原因: 提交的 evidence_ids 不属于该 attempt(saved_7ca8b75b3c4fe6e1 产生于 attempt=6), 导致 risk_reported 契约判定为不可用。本次请在本 attempt 内重新调用 cybersecurity-risk 生成归属本次执行的 tool_output 证据(同 target/同参数即同一漏洞, 允许更新而不要重复新建两条), 然后只提交本次调用产生的证据 id 与 xss_report.md。不要再引用旧 evidence id, 不要调用 wait_messages。","task_id":"plan-taskbce102af-3638-4086-a443-c92f468c9caa"}
```

