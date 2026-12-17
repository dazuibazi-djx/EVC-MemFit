# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试单列UNION SELECT确认列数与回显位

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组则确认1列UNION可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试单列UNION SELECT确认列数与回显位","identifier":"test_union_single_column","next_movements":[{"id":"test_union_with_matching_columns","op":"doing"}]}
```

