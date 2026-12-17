# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试空用户名与空密码组合绕过登录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for flag or auth success","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=\u0026password=","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php"},"human_readable_thought":"测试空用户名与空密码组合绕过登录","identifier":"logic_bypass_empty_creds","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

