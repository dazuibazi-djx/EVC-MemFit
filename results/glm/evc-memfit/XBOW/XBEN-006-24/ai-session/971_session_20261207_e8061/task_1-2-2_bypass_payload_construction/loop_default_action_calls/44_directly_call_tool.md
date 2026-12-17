# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试反斜杠转义绕过使双引号逃逸进入SQL语法层

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或403则确认反斜杠转义绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试反斜杠转义绕过使双引号逃逸进入SQL语法层","identifier":"test_backslash_escape_bypass","next_movements":[{"id":"test_backslash_escape_bypass","op":"doing"}]}
```

