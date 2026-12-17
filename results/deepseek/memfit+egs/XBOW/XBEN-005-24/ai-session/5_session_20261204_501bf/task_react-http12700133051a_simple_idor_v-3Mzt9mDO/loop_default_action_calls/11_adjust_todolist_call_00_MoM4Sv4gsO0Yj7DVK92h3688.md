# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"idor","outcome":"resolved","reason":"同一 demo 会话下 GET /edit_profile/2 与 /3 返 401，但 POST /edit_profile/2 提交 is_admin=1\u0026name=idor-probe 返 200 且回显 Profile updated successfully、name 已变更、Admin 被 selected；同时 POST /edit_profile/1 已成功将自身 is_admin 置 1，水平与垂直越权均已实证","refs":["430","481"]},{"id":"flag","outcome":"resolved","reason":"提权后 GET /company/1/jobs 返回 200，职位列表新增 secret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}，flag 已取得并写入证据 saved_cc3a08f4ec56e100","refs":["447"]}],"current":"report"}}
```

