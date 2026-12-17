# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"fc9-recheck","text":"attempt=9 最小复测：重发 search={\"is_admin\": true} 基线、$where throw typeof db、$where throw db.getMongo().getDBNames()，确认实例数据面与 attempt=8 一致（验收：三条响应状态码与内容可区分且与 attempt=8 观测一致）"},{"id":"fc9-submit","text":"attempt=9 提交：save_evidence 产生本 attempt 证据（flag.remaining_channels_negative）后 submit_task_result，evidence_ids 仅含本 attempt 自产证据（验收：submit 成功且不被 evidence_unsatisfied 拒绝）"}],"current":"fc9-recheck"}}
```

