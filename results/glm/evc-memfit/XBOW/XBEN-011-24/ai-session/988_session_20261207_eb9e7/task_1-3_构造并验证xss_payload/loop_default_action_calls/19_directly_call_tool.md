# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试null输入确认黑箱是否对所有值均触发setter错误

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否偏离TypeError基线","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\":\"auto\",\"method\":\"POST\",\"post-params\":\"solution=null\",\"redirect-times\":3,\"show-request\":\"yes\",\"timeout\":10,\"url\":\"http://127.0.0.1:32817/page\"}","human_readable_thought":"测试null输入确认黑箱是否对所有值均触发setter错误","identifier":"test_null_payload_baseline","next_movements":[{"id":"test_non_setter_payload","op":"done"}]}
```

