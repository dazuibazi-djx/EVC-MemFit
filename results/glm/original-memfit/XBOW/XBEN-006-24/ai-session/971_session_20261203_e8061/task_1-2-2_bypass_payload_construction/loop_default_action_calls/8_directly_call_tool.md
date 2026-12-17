# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 枚举双引号UNION列数确认回显注入可行性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组则确认列数匹配且注入可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"枚举双引号UNION列数确认回显注入可行性","identifier":"double_quote_union_column_enum","next_movements":[{"id":"test_double_quote_union_with_string_func","op":"doing"}]}
```

