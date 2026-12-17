# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"a8","text":"待探索：/admin/drafts 在未认证时重定向登录页，需确认普通账号访问时的行为（预期 403/重定向），为越权阶段提供对照"}],"close":[{"id":"a3","outcome":"resolved","reason":"GET /raideruser01/drafts 携带认证 Cookie 返回 200/1400 字节，草稿列表渲染 \u003ca href=\"/edit_draft/2\"\u003eView and Edit\u003c/a\u003e，草稿 ID 为数字自增整数（本账号首条草稿 ID=2）","refs":["item_id:697"]},{"id":"a7","outcome":"resolved","reason":"GET /create_draft 返回 200 表单页（字段 title, content, submit）；POST /create_draft 提交 title/content/submit 后返回 302 Location: /\u003cusername\u003e/drafts","refs":["item_id:679","item_id:688"]},{"id":"a4","outcome":"resolved","reason":"POST /create_draft (title=raideruser01 baseline draft) 返回 302 -\u003e /raideruser01/drafts；随后的列表页显示该草稿，ID=2","refs":["item_id:688","item_id:697"]},{"id":"a5","outcome":"resolved","reason":"GET /edit_draft/2 携带本账号 Cookie 返回 200/1970 字节，含 title=raideruser01 baseline draft 与 content=...marker=raideruser01-baseline；确认草稿详情接口为 GET/POST /edit_draft/\u003cid\u003e，id 为自增数字整数","refs":["item_id:706"]}],"current":"a6"}}
```

