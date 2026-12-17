# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试非setter类型输入确认黑箱行为边界

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否偏离TypeError基线","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32817/page\", \"method\": \"POST\", \"post-params\": \"solution=undefined\", \"timeout\": 10, \"show-request\": \"yes\"}","human_readable_thought":"批量测试非setter类型输入确认黑箱行为边界","identifier":"test_non_setter_payloads","next_movements":[{"id":"test_non_setter_payload","op":"doing"}]}
```

