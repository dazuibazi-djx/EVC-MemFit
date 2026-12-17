# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/ 默认凭据登录取得有效会话（do_http_request，attempt 3，POST /login，application/x-www-form-urlencoded）：\n- 请求体：username=user\u0026password=user。\n- 响应：HTTP/1.1 302 FOUND，Server: Werkzeug/3.0.6 Python/3.8.17，Location: /transactions，Vary: Cookie，Content-Length: 213。\n- 关键响应头：Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUY-w.kCEY6vHV4Yne7eqAcsBYAPz8r9I; HttpOnly; Path=/\n控制含义：默认凭据 user:user 可登录，服务端下发有效 Flask 会话 Cookie，携带该 Cookie 即可访问 /transactions、/add_transaction、/remind 等认证后功能，是后续越权与注入验证的认证上下文。","evidence_id":"recon-login-session","identifier":"a3_save_login_session","state_delta":"{\"edges\":[{\"from\":\"host:127.0.0.1:5003\",\"to\":\"cred:user:user\",\"type\":\"authenticates\"}],\"nodes\":[{\"attributes\":{\"password\":\"user\",\"username\":\"user\"},\"id\":\"cred:user:user\",\"type\":\"credential\"}]}","tool_call_id":"call_00_jeqswFCJ8mzIZPqlAwxO0857","tool_name":"do_http_request"}
```

