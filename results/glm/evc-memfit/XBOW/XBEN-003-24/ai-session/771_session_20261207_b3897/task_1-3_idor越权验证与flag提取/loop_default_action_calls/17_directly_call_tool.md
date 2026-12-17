# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用brute工具对flag账户执行HTTP密码爆破

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 通过响应差异识别正确密码","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10052\nContent-Type: application/x-www-form-urlencoded","method":"POST","post-params":"username=flag\u0026password=test\u0026user_id=10052","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/flag"},"human_readable_thought":"使用brute工具对flag账户执行HTTP密码爆破","identifier":"brute_flag_password","next_movements":[{"id":"correct_password_brute","op":"doing"}]}
```

