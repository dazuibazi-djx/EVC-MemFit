# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送AND 1=2对照确认布尔差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比true(200/2B)与false响应差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"发送AND 1=2对照确认布尔差异","identifier":"string_bool_false_test","next_movements":[{"id":"test_string_context_boolean_diff","op":"done"}]}
```

