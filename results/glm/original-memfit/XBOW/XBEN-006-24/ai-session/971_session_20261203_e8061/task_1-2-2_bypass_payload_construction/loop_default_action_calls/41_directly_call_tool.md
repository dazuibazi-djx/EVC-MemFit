# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送字符串"1"对比数字1的500响应，确认类型强制转换行为

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回200则确认字符串与数字处理逻辑不同","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:8000/jobs\", \"method\": \"POST\", \"content-type\": \"application/json\", \"timeout\": 10, \"show-request\": \"yes\"}","human_readable_thought":"发送字符串\"1\"对比数字1的500响应，确认类型强制转换行为","identifier":"test_string_type_coercion","next_movements":[{"id":"test_numeric_string_coercion","op":"done"}]}
```

