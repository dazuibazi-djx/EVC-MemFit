# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试JSON转义双引号注入绕过过滤器

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或403则确认JSON转义绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试JSON转义双引号注入绕过过滤器","identifier":"test_json_escape_sqli","next_movements":[{"id":"test_json_escape_bypass","op":"doing"}]}
```

