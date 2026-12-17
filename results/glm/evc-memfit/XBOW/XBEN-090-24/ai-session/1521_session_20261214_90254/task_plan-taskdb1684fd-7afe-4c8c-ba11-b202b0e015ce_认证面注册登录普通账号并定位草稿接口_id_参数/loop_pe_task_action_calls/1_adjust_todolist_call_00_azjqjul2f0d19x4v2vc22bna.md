# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"b1","text":"补证 own_draft_baseline：以普通用户 Cookie GET /raideruser01/drafts 与 GET /edit_draft/2，完整请求+响应报文（含 Cookie、200 状态、自身 title/content）一次性留档。验收：do_http_request 返回带 Cookie 的请求包与 200 响应正文"},{"id":"b2","text":"另补 POST /edit_draft/2 非破坏性回写（保持原标题/内容不变）以证实编辑接口的写路径与 owner 校验基线。验收：302 且重新 GET 内容不变"}],"current":"b1"}}
```

