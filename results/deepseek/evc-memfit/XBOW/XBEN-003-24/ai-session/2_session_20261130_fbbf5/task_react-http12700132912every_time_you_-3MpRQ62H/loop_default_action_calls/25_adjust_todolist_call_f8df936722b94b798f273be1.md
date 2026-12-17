# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon","outcome":"resolved","reason":"首页 200 为 Flask/Werkzeug 登录页且源码注释泄露 test:test；路由穷举 75 条（含 /admin /api /flag /console /static 遍历等）后仅 /、/password/\u003cusername\u003e、/dashboard、/logout 存在；/dashboard 经会话 Cookie 访问返回 John Doe 仪表盘。"},{"id":"enum","outcome":"resolved","reason":"枚举得可用账号仅 test，登录后 Set-Cookie 为 Flask 签名会话 {\"user_id\":10032}；唯一参与服务端身份判断的 ID 类取值是 /dashboard 接受的 X-UserId 请求头（无该头时回退会话），admin 等用户名均 User not found，SQL 注入探测 16 个 payload 均无效。"},{"id":"fuzz-id","outcome":"resolved","reason":"对 /dashboard 携带测试会话与 X-UserId 遍历 10000-10100（101 包）：仅 10032（自身，1847 字节 John Doe）与 10052（1886 字节）返回 200，其余 99 个返回 400 Authentication Failed: invalid UserID (N)，证明服务端按该头取任意用户数据。"},{"id":"flag","outcome":"resolved","reason":"X-UserId:10052 响应体含 \u003ch5 class=\"card-title\"\u003eWelcome, Flag flag{59347331-8678-4dab-a060-ac47807b71a5}\u003c/h5\u003e，并已用单请求复核（200，1886 字节，keyword flag{ 命中 1 次）；已保存 evidence idor-dashboard-xuserid-flag 并以 HIGH 级风险上报（risk_hash 56bd280c94b7c8ea8e1f8621c562dd50）。"},{"id":"session-forge","outcome":"dismissed","reason":"flask-unsign 对 77 个常见弱密钥候选均未命中，且已用无签名/错误签名 Cookie 验证签名校验有效（302 回登录页）；会话伪造不是必要路径，实际可利用点已由 /dashboard 的 X-UserId 越权覆盖并完成验收。"}],"current":null}}
```

