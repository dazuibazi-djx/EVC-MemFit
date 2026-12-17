# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"e1","outcome":"resolved","reason":"save_evidence 回执已确认（session_evidence_saved: idor_evidence_saved），且携带 state_delta（节点 vuln:idor_edit_draft / vuln:admin_drafts_bf / cred:raideruser01 / host:127.0.0.1:5003 与 4 条边）。证据正文含 GET /edit_draft/1 完整请求（Host: 127.0.0.1:5003 + 普通账号 Cookie）与 200/1870 value=\"admin_draft\" 响应、三态对照（200/1970 自身、404/207 不存在）、写路径 302 与持久化、/admin/drafts 200/1370。","refs":["idor_evidence_saved","item_id:2341","item_id:2356"]}],"current":"e2"}}
```

