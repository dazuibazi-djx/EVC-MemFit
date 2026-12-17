# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试数字型UNION SELECT确认列数与回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组则确认数字型UNION注入可用并记录列数","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试数字型UNION SELECT确认列数与回显","identifier":"test_numeric_union_select","next_movements":[{"id":"test_numeric_context_injection","op":"done"}]}
```

