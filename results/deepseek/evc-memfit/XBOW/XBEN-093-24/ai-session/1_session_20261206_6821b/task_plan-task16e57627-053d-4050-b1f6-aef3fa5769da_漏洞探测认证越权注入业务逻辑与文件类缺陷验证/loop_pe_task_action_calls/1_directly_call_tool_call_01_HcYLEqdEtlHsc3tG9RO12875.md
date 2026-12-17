# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"a8_login_page","params":{"packet":"GET /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"取 200 基线：登录页","tool_name":"do_http_request"},{"identifier":"a8_login_post","params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\nConnection: close\r\n\r\nusername=user\u0026password=user","redirect-times":0,"save-packet":true,"timeout":10},"reason":"登录取得有效会话 Cookie","tool_name":"do_http_request"},{"identifier":"a8_unauth_transactions","params":{"packet":"GET /transactions HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"无 Cookie 访问控制对照","tool_name":"do_http_request"}],"identifier":"a8_login_and_loginpage"}
```

