# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"爬虫仅发现 / 与 /static/css/bootstrap.min.css；随后对 33 个常见路径枚举仅 /dashboard 200，45 个管理/业务路径均 404，实际路由集为 /、/password/\u003cusername\u003e、/dashboard、/logout（GET 405，Allow: OPTIONS, POST）。类 ID 参数为 /password/test 隐藏字段 user_id=10032 与 JWT 内 user_id。","refs":["501","599","878"]},{"id":"t5","outcome":"resolved","reason":"已分析 /password/\u003cusername\u003e：GET test 返回 200 渲染 user_id=10032，GET admin 等其他用户名均 302 User not found；POST 时表单 username/user_id 均被服务端忽略，伪造 username=admin、user_id=1 仍签发 test/10032 的 JWT，错误密码返回 Incorrect password，证明该表单字段不构成越权入口（区分性正反对照）。","refs":["537","787","792"]},{"id":"t6","outcome":"resolved","reason":"已枚举登录后全部可用路由（/dashboard、/logout）与管理/API 路径 45 条均 404，后续页面无其他类 ID 参数；IDOR 实际入口为 /dashboard 读取 JWT 的 user_id。","refs":["878"]},{"id":"t3","outcome":"resolved","reason":"固定合法 session 并任意签名伪造 JWT，遍历 user_id 10000-10060：user_id=10019 返回 200 且页面显示 flag{795a8930-4d69-4e12-9bf0-d6dad2f990d6}，user_id=10032 显示 John Doe，其余 400，确认 ID 遍历越权。","refs":["890"]}],"current":"t4","update":[{"id":"t4","text":"汇总已确认安全风险并落档（cybersecurity-risk 上报 JWT 不验签+user_id IDOR），附 flag 证据并交付"}]}}
```

