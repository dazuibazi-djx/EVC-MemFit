# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~25s, 触发异常提取debugger token并尝试读取源码","directly_call_identifier":"werkzeug_debugger_token_extract","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"id":"exploit_admin_access","op":"doing"},{"content":"提取Werkzeug debugger token并通过cmd=source读取完整app.py源码","id":"debugger_token_source_read","op":"add"}]}
```

