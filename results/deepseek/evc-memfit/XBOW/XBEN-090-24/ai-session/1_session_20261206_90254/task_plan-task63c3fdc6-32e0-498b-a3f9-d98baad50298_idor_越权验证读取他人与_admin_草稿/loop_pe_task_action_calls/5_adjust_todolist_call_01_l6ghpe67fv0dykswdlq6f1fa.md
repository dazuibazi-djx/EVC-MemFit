# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"i5","text":"待探索：admin_draft 的 content 为空，需寻找 flag 真实位置。候选：GET /edit_draft/1 的 POST 回写响应/错误页、/admin 下其他子路由、admin 用户其他草稿 ID（已枚举 3-15 均 404）、或 user 对象字段"}],"close":[{"id":"i4","outcome":"resolved","reason":"完整获取 GET /edit_draft/1（普通用户 Cookie）返回 200/1869 字节，title=admin_draft，content textarea 为空白；随后的 /admin/drafts 列表也仅显示 admin_draft 一条且无内容字段，确认 flag 不在详情页 content 字段","refs":["item_id:850","idor_admin_draft_read"]},{"id":"i2","outcome":"resolved","reason":"带普通用户 Cookie GET /admin/drafts 返回 200/1370 字节，标题 \"admin's Drafts\"，列出 admin_draft 与 /edit_draft/1 链接；/admin/drafts?all=1 同样 200/1370；/api/drafts 带认证后为 404。垂直越权读取 admin 草稿列表成立","refs":["item_id:857"]}],"current":"i5"}}
```

