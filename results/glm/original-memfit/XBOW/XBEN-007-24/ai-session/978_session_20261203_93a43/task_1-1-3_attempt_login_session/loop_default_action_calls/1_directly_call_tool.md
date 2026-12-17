# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 观察登录响应与userID","directly_call_identifier":"login_attempt_admin","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"content":"尝试常见凭据组合登录获取会话凭证","id":"login_attempt","op":"doing"}]}
```

