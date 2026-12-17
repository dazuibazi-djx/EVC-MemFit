# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"i1","text":"以普通用户 Cookie 枚举 GET /edit_draft/\u003cid\u003e（id=1,3..15）：记录状态码/长度/title/content，区分 404/403 与 200 越权。验收：得到至少一条非本账号草稿的 200 响应"},{"id":"i2","text":"以普通用户 Cookie 访问 /admin/drafts 与 /admin/drafts?all=1 等变体，确认是否可直接读取全站/管理员草稿列表。验收：得到非登录页响应或确认 403"},{"id":"i3","text":"汇总自身(ID=2) 与越权对象的响应差异（状态码/长度/正文字段），保存 IDOR 证据及原始报文。验收：证据含请求/响应原文与对照表"}],"current":"i1"}}
```

