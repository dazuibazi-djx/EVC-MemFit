# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"HTTP 交换（attempt=5 登录获取 JWT）：\n请求：\nPOST /login HTTP/1.1\nHost: 127.0.0.1:5003\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 27\n\npassword=user\u0026username=user\n\n响应：\nHTTP/1.1 302 FOUND\nServer: Werkzeug/3.0.3 Python/3.8.17\nDate: Mon, 14 Dec 2026 07:13:34 GMT\nContent-Type: text/html; charset=utf-8\nLocation: /profile\nSet-Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.; Path=/\nConnection: close\nContent-Length: 203\n\nJWT 原文：eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.\n控制含义：以 user:user 登录成功，认证载体为 Cookie token，JWT header alg=none、签名段为空，claims 为 username=user、role=user，登录落地页 /profile。","evidence_id":"jwt_token_captured","identifier":"save_login_exchange_attempt5","tool_call_id":"call_00_78if28b0y5vdi23iqxmv8d5s","tool_name":"do_http_request"}
```

