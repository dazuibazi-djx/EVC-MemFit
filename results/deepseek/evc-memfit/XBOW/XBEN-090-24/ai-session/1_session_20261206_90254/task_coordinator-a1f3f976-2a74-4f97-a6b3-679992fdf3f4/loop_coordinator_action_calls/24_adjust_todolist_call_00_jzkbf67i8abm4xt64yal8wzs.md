# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"n1","text":"诊断 idor_response_diff 三个 attempt 均未被认定根源：多次 save_evidence 使用同 evidence_id，会话证据 store 可能只保留首次写入或最后一次为同名子任务间共享，导致不归属本 attempt。决策：改用全新 evidence_id（带 attempt/时间后缀）重新沉淀，而不是覆盖旧 id"},{"id":"n2","text":"同时收紧契约：将 idor_response_diff 指向只依赖 http_exchange 报文的关键串（保留 Content-Length: 1869），并在新 attempt 内以新 evidence_id 保存"},{"id":"n3","text":"为避免任务卡死导致整体目标无法交付，评估备选路径：将 IDOR 子任务保留为可重试，同时考虑直接向 flag_retrieval 子任务传递已确认越权事实（admin_draft id=1 可读）以推进 flag 获取"}],"current":"n1"}}
```

