# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试双引号上下文UNION SELECT回显注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比基线81B与空数组2B，若返回非空数据则确认UNION注入可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试双引号上下文UNION SELECT回显注入","identifier":"double_quote_union_bypass","next_movements":[{"id":"bypass_allowlist","op":"doing"}]}
```

