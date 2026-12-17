# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用test:test登录并分析响应中的ID参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to browser if redirect fails","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32791/"},"human_readable_thought":"使用test:test登录并分析响应中的ID参数","identifier":"login_test_account","next_movements":[{"id":"login_test_account","op":"doing"}]}
```

