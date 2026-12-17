# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证双引号是否被过滤以及能否成功闭合属性触发XSS","directly_call_identifier":"test_double_quote_closure","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"show-request":"yes","timeout":10},"next_movements":[{"id":"test_html_entity_bypass_retry","op":"done"},{"content":"测试双引号是否被过滤，尝试使用 \" 闭合属性并注入 onerror 触发XSS","id":"test_double_quote_closure","op":"add"}]}
```

