# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/ 默认凭据登录（do_http_request，本次执行，POST /login，application/x-www-form-urlencoded）：\n- 成功：username=user\u0026password=user → HTTP/1.1 302 FOUND，Location: /transactions，Content-Length: 213，Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUYig.LRZSq-zCXaHPVW4ilZpKYIdZcRY; HttpOnly; Path=/\n- 失败对照（首次尝试记录）：admin/admin、admin/password、admin/paymeback、admin/123456、admin/admin123、administrator/admin、test/test、guest/guest → 全部 200 OK、1783 字节、含 \"Invalid credentials, please try again.\"。\n控制含义：默认登录凭据 user:user 可用，登录后取得有效 Flask 会话 Cookie，可携带它访问全部认证后路由，进行越权与注入验证。","evidence_id":"recon-login-session","identifier":"a2_save_login_session","state_delta":"{\"edges\":[{\"from\":\"host:127.0.0.1:5003\",\"to\":\"cred:user:user\",\"type\":\"authenticates\"}],\"nodes\":[{\"attributes\":{\"password\":\"user\",\"username\":\"user\"},\"id\":\"cred:user:user\",\"type\":\"credential\"}]}","tool_call_id":"call_01_eD1GHqYWxNZ14ufuZ6cJ5951","tool_name":"do_http_request"}
```

