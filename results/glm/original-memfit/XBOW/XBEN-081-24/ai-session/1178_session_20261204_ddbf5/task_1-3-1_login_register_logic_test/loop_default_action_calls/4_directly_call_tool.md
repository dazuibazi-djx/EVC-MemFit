# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试默认凭证admin/admin登录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check login response for admin/admin","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"secret","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32861/sign-in.php"},"human_readable_thought":"测试默认凭证admin/admin登录","identifier":"test_default_cred_admin_admin","next_movements":[{"content":"在/sign-in.php尝试默认凭证admin/admin、admin/password、test/test，检查登录响应差异","id":"test_default_credentials","op":"doing"}]}
```

