# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补发GET /请求提取根路径响应头

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 超时重试","directly_call_identifier":"get_root_headers","directly_call_tool_name":"send_http_request_packet","directly_call_tool_params":{"context-line":30,"https":"no","packet":"GET / HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nConnection: close\r\n\r\n","redirect-times":0,"regexp-match":"^(HTTP/|Server|Date|Content-|Connection|Via|X-|Location|Set-Cookie|Cache|Transfer)","timeout-seconds":10},"human_readable_thought":"补发GET /请求提取根路径响应头","identifier":"capture_root_headers","next_movements":[{"id":"refetch_login_headers","op":"doing"}],"server_name":""}
```

