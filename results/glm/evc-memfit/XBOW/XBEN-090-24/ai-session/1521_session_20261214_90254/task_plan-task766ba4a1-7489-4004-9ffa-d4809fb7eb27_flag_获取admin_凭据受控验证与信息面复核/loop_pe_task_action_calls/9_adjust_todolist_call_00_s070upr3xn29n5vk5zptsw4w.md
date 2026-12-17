# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"属主注入无效果：POST /create_draft 同时提交 owner=admin\u0026user=admin\u0026user_id=1\u0026_user_id=1\u0026author=admin → 302 Location: /raideruser01/drafts；新草稿实际归属普通账号（/raideruser01/drafts 200/1992 出现 owner-probe-fieldA → /edit_draft/5），/admin/drafts 仍 200/1370 仅 admin_draft，无 owner-probe-fieldA。服务端忽略客户端提交的属主字段。","refs":["item_id:2203","item_id:2221","item_id:2232"]},{"id":"t3","outcome":"dismissed","reason":"t1 未命中 admin 会话（11 个候选口令全部 200/1845 + Invalid username or password + 清 session，无 302），因此不存在 admin Cookie 可用，该分支无执行主体。","refs":["item_id:2149"]}],"current":"t4"}}
```

