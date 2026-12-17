# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Packet模式登录以捕获Set-Cookie头用于后续带会话Fuzz

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to use_browser if Set-Cookie absent","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"timeout\": 10, \"redirect-times\": 0, \"show-request\": \"yes\"}","human_readable_thought":"使用Packet模式登录以捕获Set-Cookie头用于后续带会话Fuzz","identifier":"login_capture_session_cookie","next_movements":[{"id":"fuzz_with_session_cookie","op":"doing"}]}
```

