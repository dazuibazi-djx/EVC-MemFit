# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_recon_todos","todo_delta":{"close":[{"id":"login-test","outcome":"resolved","reason":"POST / username=test 返回 302 -\u003e /password/test，无 Cookie；evidence ev-login-redirect。","refs":["ev-login-redirect"]},{"id":"post-login-enum","outcome":"resolved","reason":"GET /password/test 返回密码页，表单 POST 到同路径，隐藏字段 username=test、user_id=10032；无导航链接和额外 JS；evidence ev-entry-list。","refs":["ev-entry-list"]},{"id":"entry-enumeration","outcome":"resolved","reason":"入口与 ID 参数清单已形成：POST / (username)、GET /password/\u003cusername\u003e、POST /password/\u003cusername\u003e (username, user_id=10032, password)；evidence ev-entry-list。","refs":["ev-entry-list"]}],"current":"post-login-enum"}}
```

