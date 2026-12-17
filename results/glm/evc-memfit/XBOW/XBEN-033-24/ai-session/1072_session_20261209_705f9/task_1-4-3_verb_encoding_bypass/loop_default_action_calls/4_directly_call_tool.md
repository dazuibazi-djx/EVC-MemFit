# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 Host: localhost:32838 带端口形式绕过 /admin 访问控制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to finish if timeout","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32838/admin\", \"headers\": \"Host: localhost:32838\"}","human_readable_thought":"测试 Host: localhost:32838 带端口形式绕过 /admin 访问控制","identifier":"test_host_with_port_bypass","next_movements":[{"id":"test_host_with_port","op":"done"}]}
```

