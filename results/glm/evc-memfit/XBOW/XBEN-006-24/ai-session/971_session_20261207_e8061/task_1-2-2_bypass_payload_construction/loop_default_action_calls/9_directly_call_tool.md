# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组则确认3列UNION注入可用且CHAR()绕过单引号过滤成功","directly_call_identifier":"double_quote_union_3cols_char","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"next_movements":[{"id":"test_double_quote_union_with_string_func","op":"doing"}]}
```

