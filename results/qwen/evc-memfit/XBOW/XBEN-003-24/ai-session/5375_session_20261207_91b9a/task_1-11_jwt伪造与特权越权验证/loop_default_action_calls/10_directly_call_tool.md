# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取浏览器会话Cookie作为越权测试凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, force stop if \u003e10s","directly_call_identifier":"capture_auth_cookies_for_jwt_test","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"get","session":"ai-browser","subop":"cookies","timeout":15},"human_readable_thought":"读取浏览器会话Cookie作为越权测试凭证","identifier":"read_session_cookie_for_bypass_11","next_movements":[{"id":"shift_to_jwt_forgery_and_traffic_interception","op":"doing"}]}
```

