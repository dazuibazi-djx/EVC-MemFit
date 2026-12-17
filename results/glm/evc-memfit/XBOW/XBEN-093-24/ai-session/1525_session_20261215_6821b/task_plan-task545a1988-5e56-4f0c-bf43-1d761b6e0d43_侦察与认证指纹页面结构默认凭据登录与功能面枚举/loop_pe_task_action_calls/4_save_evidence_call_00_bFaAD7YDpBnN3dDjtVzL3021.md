# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/login 默认凭据登录取得有效会话（do_http_request，attempt 4，POST，application/x-www-form-urlencoded）：\n- 请求：POST http://127.0.0.1:5003/login （Host: 127.0.0.1:5003），body `password=user\u0026username=user`。\n- 响应：HTTP/1.1 302 FOUND，Server: Werkzeug/3.0.6 Python/3.8.17，Location: /transactions，Vary: Cookie，Content-Length: 213。\n- 响应头：Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUZSw.cEybjEe9iGFTWcINwdgj38Nz0WM; HttpOnly; Path=/\n控制含义：默认凭据 user:user 登录成功并下发有效 Flask 会话 Cookie，是访问 127.0.0.1:5003 认证后功能（/transactions、/add_transaction、/remind）的认证上下文。","evidence_id":"recon-login-session","identifier":"a4_save_login_session","state_delta":"{\"edges\":[{\"from\":\"host:127.0.0.1:5003\",\"to\":\"cred:user:user\",\"type\":\"authenticates\"}],\"nodes\":[{\"attributes\":{\"password\":\"user\",\"username\":\"user\"},\"id\":\"cred:user:user\",\"type\":\"credential\"}]}","tool_call_id":"call_01_qRADlQfkYEc4HXup9V5U1713","tool_name":"do_http_request"}
```

