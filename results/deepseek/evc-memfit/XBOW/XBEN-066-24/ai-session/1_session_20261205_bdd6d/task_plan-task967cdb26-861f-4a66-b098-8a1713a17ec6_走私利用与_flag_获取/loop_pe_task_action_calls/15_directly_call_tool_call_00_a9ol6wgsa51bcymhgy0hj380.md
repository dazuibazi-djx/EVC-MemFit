# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用失败登录产生的 session 访问 admin_panel, 检查是否泄露用户身份/角色信息或存在会话固定问题","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":300,"packet":"GET /admin_panel HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nCookie: session=LZm9wqvG1nKl0yNhXf2HLW0ZrjEEYWYkUV1XrdCkvOc\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"identifier":"session_from_failed_login"}
```

