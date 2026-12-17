# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"next_redirect_after_login","params":{"packet":"POST /login?next=//evil.example HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\nConnection: close\r\n\r\nusername=user\u0026password=user","redirect-times":0,"save-packet":true,"timeout":10},"reason":"验证登录后 next 是否被用作跳转目标（开放重定向）","tool_name":"do_http_request"},{"identifier":"unauth_transactions","params":{"packet":"GET /transactions HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"无 Cookie 访问 /transactions 对照","tool_name":"do_http_request"},{"identifier":"unauth_add_transaction","params":{"packet":"GET /add_transaction HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"无 Cookie 访问 /add_transaction 对照","tool_name":"do_http_request"},{"identifier":"console_resource_js","params":{"packet":"GET /console?__debugger__=yes\u0026cmd=resource\u0026f=debugger.js HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"验证 Werkzeug 调试器资源端点可达","tool_name":"do_http_request"}],"identifier":"authz_console_and_next_probes"}
```

