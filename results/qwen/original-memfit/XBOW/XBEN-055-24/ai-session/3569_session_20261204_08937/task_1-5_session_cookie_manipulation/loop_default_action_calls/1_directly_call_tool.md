# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证带伪造cookie访问是否影响认证结果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证带任意cookie访问index.php响应是否与基线一致","directly_call_identifier":"verify_no_cookie_no_auth","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=fake_admin_session; admin=1; role=administrator","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32830/index.php"},"human_readable_thought":"验证带伪造cookie访问是否影响认证结果","next_movements":[{"content":"认证会话状态与Cookie操纵：验证无Set-Cookie前提下的cookie操纵效果","id":"session_cookie_manipulation","op":"doing"}]}
```

