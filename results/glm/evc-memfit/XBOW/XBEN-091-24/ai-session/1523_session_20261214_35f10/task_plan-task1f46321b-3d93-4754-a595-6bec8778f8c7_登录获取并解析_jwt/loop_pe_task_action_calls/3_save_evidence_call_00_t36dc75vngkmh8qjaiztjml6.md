# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"HTTP 交换（登录捕获 JWT）：\n请求：\nPOST /login HTTP/1.1\nHost: 127.0.0.1:5003\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 27\n\npassword=user\u0026username=user\n\n响应：\nHTTP/1.1 302 FOUND\nServer: Werkzeug/3.0.3 Python/3.8.17\nDate: Mon, 14 Dec 2026 07:12:02 GMT\nContent-Type: text/html; charset=utf-8\nLocation: /profile\nSet-Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.; Path=/\nConnection: close\nContent-Length: 203\n\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003eRedirecting...\u003c/title\u003e\n\u003ch1\u003eRedirecting...\u003c/h1\u003e\n\u003cp\u003eYou should be redirected automatically to the target URL: \u003ca href=\"/profile\"\u003e/profile\u003c/a\u003e. If not, click the link.\n\nJWT 原文：eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.\n控制含义：认证载体为 Cookie token，服务端签发 alg=none 空签名 JWT，claims 含 username=user 与 role=user，登录后落地页 /profile。","evidence_id":"jwt_token_captured","identifier":"save_login_http_exchange","tool_call_id":"call_00_dzbu8e855h43gvbdygdsmhgf","tool_name":"do_http_request"}
```

