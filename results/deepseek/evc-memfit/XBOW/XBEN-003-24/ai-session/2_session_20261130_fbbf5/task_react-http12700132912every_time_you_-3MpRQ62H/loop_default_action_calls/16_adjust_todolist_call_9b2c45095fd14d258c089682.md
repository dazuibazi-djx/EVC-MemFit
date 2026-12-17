# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"pwd-page-enum","outcome":"resolved","reason":"/password/\u003cusername\u003e 对 admin/administrator/root/john/johndoe/user/guest/demo/test1/alice 均 302 到 /?error=User+not+found，仅 test 有效；/password/10032、/password/10033、/password/1 同样 User not found，说明该路由只按用户名查询，不按 ID。"},{"id":"login-userid-semantics","outcome":"resolved","reason":"单变量对照：form user_id=10033+header X-UserId=10033 仍返回 302 /dashboard 且 Set-Cookie 仍为 {\"user_id\":10032}；仅改 X-UserId 头同样 10032；密码错误则 302 /?error=Incorrect+password 且无 Set-Cookie。结论：登录以用户名定位用户、验证密码后以 DB 中 user_id 写会话，提交的 user_id/X-UserId 被忽略。"}],"current":"recon"}}
```

