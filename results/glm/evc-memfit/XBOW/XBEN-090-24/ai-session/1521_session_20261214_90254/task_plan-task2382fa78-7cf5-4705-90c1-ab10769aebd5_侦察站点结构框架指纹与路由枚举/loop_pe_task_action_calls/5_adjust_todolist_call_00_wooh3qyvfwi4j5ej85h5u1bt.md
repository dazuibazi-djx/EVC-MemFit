# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r5","text":"待探索：/admin/drafts 和 /api/drafts 未登录重定向到登录页(302→Login)，需认证后重访确认是否真实存在与草稿列表接口；POST /login 表单字段 username/password","text_note":""},{"id":"r6","text":"待探索：/dashboard 与 /logout 返回登录页，确认登录后行为"}],"close":[{"id":"r1","outcome":"resolved","reason":"do_http_request GET http://127.0.0.1:5003/ 返回 200，Server 头 Werkzeug/3.0.6 Python/3.8.17，body 1706 字节，标题 Login，导航含 /register 与 /login 链接","refs":["item_id:532"]},{"id":"r2","outcome":"resolved","reason":"39 条路径批量请求完成，输出 Results Summary Table：200 共 6 条（/login /register /dashboard /api/drafts /logout /admin/drafts），404 共 33 条","refs":["item_id:541"]}],"current":"r3","update":[{"id":"r1","text":"采集首页 http://127.0.0.1:5003/ ：已得到 200，Server: Werkzeug/3.0.6 Python/3.8.17，标题 Blog Raider，含 /register 与 /login 链接，无 Set-Cookie"},{"id":"r2","text":"采集常见路径：39 条已发，200 仅 /login /register /dashboard /api/drafts /logout /admin/drafts（后四个为登录页重定向），其余 404"}]}}
```

