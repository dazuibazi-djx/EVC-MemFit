# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t6","text":"待探索：/edit_profile/1 表单字段与提交端点（可能为 POST /edit_profile/{id}），需拿到原始字段名与提交方式"}],"close":[{"id":"t1","outcome":"resolved","reason":"首页返回 uvicorn 应用登录页（GET / 200），爬虫确认 /token 为 POST 登录端点；带 demo 凭据登录后 /company/1/jobs 导航暴露 /edit_profile/1，路由清单已拿到。"},{"id":"t2","outcome":"resolved","reason":"POST /token username=demo\u0026password=demo 返回 303 Location /company/1/jobs 且 set-cookie: access_token=\"Bearer eyJ...\"，JWT payload sub=1；携带该 Cookie 访问 /company/1/jobs 返回 200 并显示 demo Job，会话有效。"}],"current":"t6"}}
```

