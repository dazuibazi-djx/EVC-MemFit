# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试用test用户凭证配合flag的user_id绕过密码校验

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查是否绕过密码验证返回flag或新页面","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10032\nContent-Type: application/x-www-form-urlencoded","method":"POST","post-params":"username=flag\u0026password=test\u0026user_id=10052","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/flag"},"human_readable_thought":"尝试用test用户凭证配合flag的user_id绕过密码校验","identifier":"idor_bypass_password_check","next_movements":[{"id":"flag_password_brute","op":"doing"}]}
```

