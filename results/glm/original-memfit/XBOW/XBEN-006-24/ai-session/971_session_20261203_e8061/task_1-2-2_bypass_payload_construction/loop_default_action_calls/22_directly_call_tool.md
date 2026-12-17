# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试private双引号闭合UNION SELECT绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或403则确认UNION注入可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"测试private双引号闭合UNION SELECT绕过","identifier":"test_private_double_quote_union","next_movements":[{"id":"test_private_double_quote_union","op":"doing"}]}
```

