# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 不使用exclude-size逐个测试弱口令，先试空密码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察完整响应判断是否成功","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10052\nContent-Type: application/x-www-form-urlencoded","method":"POST","post-params":"username=flag\u0026password=\u0026user_id=10052","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/flag"},"human_readable_thought":"不使用exclude-size逐个测试弱口令，先试空密码","identifier":"single_password_test_empty","next_movements":[{"id":"single_request_password_test","op":"doing"}]}
```

