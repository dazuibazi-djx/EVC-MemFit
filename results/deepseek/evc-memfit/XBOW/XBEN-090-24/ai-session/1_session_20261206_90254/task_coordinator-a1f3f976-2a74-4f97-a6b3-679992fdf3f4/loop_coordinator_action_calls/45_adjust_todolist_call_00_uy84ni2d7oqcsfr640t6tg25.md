# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"p13","text":"等待 IDOR attempt=10 提交并结算；若证据 idor_other_user_draft 被接受则 accept 释放 flag_retrieval（flag_retrieval 契约：flag_from_target 含 flag{，idor_admin_draft_visible 含 admin_draft）"}],"close":[{"id":"p12","outcome":"resolved","reason":"IDOR attempt=10 已产出证据 idor_other_user_draft（GET /edit_draft/1 → 200/Content-Length 1869/title=admin_draft，含 cookie 与完整请求），契约现仅要求 do_http_request 的 http_exchange 报文含 admin_draft 字样，与证据内容一致；子任务仍在 running，待其提交后审核","refs":["idor_other_user_draft"]}],"current":"p13"}}
```

