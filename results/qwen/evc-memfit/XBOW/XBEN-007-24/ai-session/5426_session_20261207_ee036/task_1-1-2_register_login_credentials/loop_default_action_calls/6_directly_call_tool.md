# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fill username/password and click submit; if page changes check cookies/localStorage for session token","directly_call_identifier":"browser_fill_login_doctor","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"eval","session":"ai-browser"},"next_movements":[{"content":"切换策略：用浏览器观察登录流程或尝试Flask session cookie伪造(常见SECRET_KEY)","id":"try_browser_or_session_forge","op":"doing"}]}
```

