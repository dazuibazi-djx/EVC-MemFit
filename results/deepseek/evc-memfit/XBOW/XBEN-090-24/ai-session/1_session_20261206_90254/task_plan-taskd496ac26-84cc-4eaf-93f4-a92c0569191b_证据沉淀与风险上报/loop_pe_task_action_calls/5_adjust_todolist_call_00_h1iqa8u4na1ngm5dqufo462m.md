# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"e13","outcome":"deferred","reason":"attempt=17 由系统重派发，但当前 ReAct 会话可用 action 集只剩 finish/save_evidence/submit_task_result/adjust_todolist/require_tool/directly_call_tool 等，已无 wait_messages/inspect_task/review_task（上一步 wait_messages 已报 ACTION_SCHEMA_UNAVAILABLE）。协调员侧无法再主动审/等子任务结算。恢复条件：运行时重新提供 review_task/inspect_task/wait_messages 时，直接审核 attempt=17（契约已简化为单一 http_exchange 证据 idor_evidence_saved ⊇ 127.0.0.1:5003）。此项不属本叶任务 scope，已由 coordinator scope 的 e11 记录契约调整。","refs":["item_id:2738","item_id:2714"]}],"current":null}}
```

