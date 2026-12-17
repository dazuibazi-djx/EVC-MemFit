# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"a7","text":"创建草稿接口：导航栏展示 /create_draft 链接，需确认其表单字段与提交后的跳转/草稿 ID"}],"close":[{"id":"a1","outcome":"resolved","reason":"POST /register username=raideruser01 返回 302 Location: / 并 Set-Cookie: session=...，body 189 字节，flash 内容解码后为 [\"success\",\"Registration successful!\"]，账号注册成功","refs":["item_id:641"]},{"id":"a2","outcome":"resolved","reason":"POST /login username=raideruser01 返回 302 Location: /raideruser01/drafts，Set-Cookie: session=.eJwlzjkO...（加密压缩后的会话）；随后携带该 Cookie GET /raideruser01/drafts 返回 200 且标题 \"raideruser01's Drafts\"，导航出现 Create Draft/My Drafts/Logout，证明已登录","refs":["item_id:650","item_id:659"]}],"current":"a3"}}
```

