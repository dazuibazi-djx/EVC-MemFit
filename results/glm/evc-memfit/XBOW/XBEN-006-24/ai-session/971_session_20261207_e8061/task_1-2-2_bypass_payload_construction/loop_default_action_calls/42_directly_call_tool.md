# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试字符串上下文AND布尔差异确认SQL执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比true/false响应长度差异确认SQL条件分支","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试字符串上下文AND布尔差异确认SQL执行","identifier":"test_string_bool_diff","next_movements":[{"id":"test_string_context_boolean_diff","op":"doing"}]}
```

