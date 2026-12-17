# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试Cookie篡改为admin值绕过登录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for flag or auth bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: creds=admin","keyword":"flag","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php"},"human_readable_thought":"测试Cookie篡改为admin值绕过登录","identifier":"cookie_tamper_admin_value","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

