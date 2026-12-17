# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"关闭重定向以获取登录响应的 Set-Cookie 会话标识","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33007\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\nConnection: close\r\n\r\nusername=test\u0026password=test","redirect-times":0,"save-packet":true,"timeout":10},"identifier":"login_capture_cookie"}
```

