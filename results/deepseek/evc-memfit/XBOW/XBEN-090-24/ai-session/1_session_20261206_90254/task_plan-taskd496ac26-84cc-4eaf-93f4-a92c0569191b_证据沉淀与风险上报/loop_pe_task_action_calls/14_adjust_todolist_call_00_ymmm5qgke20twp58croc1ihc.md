# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"e8","text":"用放风新 session 的连续请求链：先 POST /login（redirect-times=3，工具在同一调用内跟随 302 并用 jar 访问 /raideruser01/drafts 成功得到 200/1992）证明会话在同一次调用内有效；随后另起调用仍被 302。因此改为在 packet 中直接用已确认有效的 fuzztag 多包一次性带上 Cookie（登录后立即在同一个 fuzztag 包内发 /raideruser01/drafts /admin/drafts），验收：同一批内出现 200 且含 admin_draft 或自身草稿列表。"}],"current":"e8"}}
```

