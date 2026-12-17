# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试反斜杠转义双引号使SQL注入payload逃逸JSON字符串边界

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或500则确认反斜杠转义绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试反斜杠转义双引号使SQL注入payload逃逸JSON字符串边界","identifier":"test_backslash_escape_double_quote_sqli","next_movements":[{"id":"enumerate_columns_order_by","op":"done"},{"content":"测试反斜杠转义双引号绕过: 发送 back-end\\\" OR \\\"1\\\"=\\\"1 利用JSON解析后双引号逃逸进入SQL语法层","id":"test_backslash_escape_sqli","op":"add"}]}
```

