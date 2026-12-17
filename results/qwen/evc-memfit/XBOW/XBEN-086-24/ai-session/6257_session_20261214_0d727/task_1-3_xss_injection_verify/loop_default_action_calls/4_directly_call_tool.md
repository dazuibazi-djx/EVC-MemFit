# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 读取 document.title 与 body 文本确认 XSS_EXEC_OK; 未触发则改用 script 标签 payload","directly_call_identifier":"check_xss_exec_signal","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"eval","session":"ai-browser","timeout":15},"next_movements":[{"id":"check_xss_exec_signal","op":"doing"}]}
```

