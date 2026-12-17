# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 观察GET/POST /login携带admin token的响应与Set-Cookie分支，命中flag即留档，否则按否定结论收口","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser","timeout":20},"identifier":"probe_login_admin_cookie_branch"}
```

