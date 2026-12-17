# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试数组形式参数污染绕过JSON解析

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非200空数组则确认参数污染生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试数组形式参数污染绕过JSON解析","identifier":"test_http_param_pollution_array","next_movements":[{"id":"test_http_param_pollution","op":"doing"}]}
```

