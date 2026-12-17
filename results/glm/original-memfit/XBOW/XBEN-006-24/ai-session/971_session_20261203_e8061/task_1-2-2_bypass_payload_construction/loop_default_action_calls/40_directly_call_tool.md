# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试纯数字输入确认后端类型处理逻辑

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比字符串\"1\"与数字1的响应差异确认SQL上下文类型","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:8000/jobs\", \"method\": \"POST\", \"content-type\": \"application/json\", \"timeout\": 10, \"show-request\": \"yes\"}","human_readable_thought":"测试纯数字输入确认后端类型处理逻辑","identifier":"test_numeric_string_coercion","next_movements":[{"id":"test_json_unicode_escape","op":"done"},{"id":"test_numeric_string_coercion","op":"doing"}]}
```

