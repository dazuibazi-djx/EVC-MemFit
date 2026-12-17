# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比基线81B与空数组2B，若返回数据则确认双引号数字型注入","directly_call_identifier":"double_quote_numeric_or_true","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"next_movements":[{"id":"bypass_allowlist","op":"doing"}]}
```

