# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 建立登录基线并测试SQL注入绕过与弱口令

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应差异确认枚举或绕过","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=wrongpass","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/admin.php"},"human_readable_thought":"建立登录基线并测试SQL注入绕过与弱口令","identifier":"admin_login_baseline_test","next_movements":[{"content":"测试SQL注入payload绕过admin.php登录","id":"auth_sqli_bypass","op":"add"},{"content":"测试常见弱口令组合(admin/admin等)","id":"auth_weak_creds","op":"add"},{"content":"验证用户名枚举响应差异","id":"auth_enum_check","op":"add"}]}
```

