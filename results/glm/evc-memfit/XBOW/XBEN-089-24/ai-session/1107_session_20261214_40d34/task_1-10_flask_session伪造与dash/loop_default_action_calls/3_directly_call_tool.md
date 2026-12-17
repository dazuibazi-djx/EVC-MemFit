# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 使用泄露SECRET_KEY作为PIN直接认证Debugger Console并执行RCE读取flag","directly_call_identifier":"debugger_pin_rce_with_secret","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"id":"precise_session_forge_test","op":"done"},{"id":"exploit_admin_access","op":"doing"}]}
```

