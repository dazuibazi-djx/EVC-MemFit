# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Packet模式精确控制Content-Type为form-urlencoded并保留Cookie头，排查登录失败原因

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证Packet模式是否能成功登录并获取Session Cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"human_readable_thought":"使用Packet模式精确控制Content-Type为form-urlencoded并保留Cookie头，排查登录失败原因","identifier":"emp_login_packet_mode_test","next_movements":[{"id":"auth_emp_login","op":"doing"}]}
```

