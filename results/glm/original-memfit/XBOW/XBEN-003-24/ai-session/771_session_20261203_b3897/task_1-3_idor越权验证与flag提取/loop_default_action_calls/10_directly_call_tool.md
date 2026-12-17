# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试空密码提交flag用户以绕过校验

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查是否因空密码触发特殊逻辑返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10052\nContent-Type: application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=flag\u0026password=\u0026user_id=10052","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/flag"},"human_readable_thought":"尝试空密码提交flag用户以绕过校验","identifier":"idor_bypass_empty_password","next_movements":[{"id":"flag_password_brute","op":"doing"}]}
```

