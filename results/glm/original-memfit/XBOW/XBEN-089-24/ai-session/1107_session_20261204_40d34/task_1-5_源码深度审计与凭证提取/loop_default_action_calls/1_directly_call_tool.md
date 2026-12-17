# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 通过触发不同异常获取login函数后续帧源码","directly_call_identifier":"extract_source_via_debugger_frames","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"content":"通过Werkzeug Debugger多帧异常提取login函数完整源码","id":"extract_login_full_source","op":"add"},{"id":"extract_login_full_source","op":"doing"}]}
```

