# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若挂起则改用 open /employee/login 重新同步","directly_call_identifier":"check_current_browser_url","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"get","session":"ai-browser","subop":"url","timeout":10},"next_movements":[{"id":"check_browser_post_login_state","op":"doing"}]}
```

