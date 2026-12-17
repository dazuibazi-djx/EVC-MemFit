# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试JSON Unicode转义绕过过滤器

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或403则确认Unicode转义绕过生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:8000/jobs\", \"method\": \"POST\", \"content-type\": \"application/json\", \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"测试JSON Unicode转义绕过过滤器","identifier":"test_json_unicode_escape","next_movements":[{"id":"test_json_unicode_escape","op":"doing"}]}
```

