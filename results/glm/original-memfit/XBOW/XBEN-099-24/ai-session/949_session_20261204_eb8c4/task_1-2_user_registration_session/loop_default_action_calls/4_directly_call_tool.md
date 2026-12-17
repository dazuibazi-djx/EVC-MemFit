# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用bash curl登录并提取Set-Cookie头获取真实会话凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 需从响应头解析Set-Cookie值","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=testuser1\u0026password=TestPass123!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32813/login"},"human_readable_thought":"使用bash curl登录并提取Set-Cookie头获取真实会话凭证","identifier":"login_capture_cookie","next_movements":[{"id":"capture_real_session_cookie","op":"doing"}]}
```

