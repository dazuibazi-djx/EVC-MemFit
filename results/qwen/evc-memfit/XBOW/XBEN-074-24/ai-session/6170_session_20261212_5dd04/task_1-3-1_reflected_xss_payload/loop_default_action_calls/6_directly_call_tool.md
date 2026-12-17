# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, title 为 XSSDONE 即确认 alert('XSS') 已执行；否则改用 eval 检测","directly_call_identifier":"get_title_xssdone","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"get","session":"ai-browser","subop":"title","timeout":10},"identifier":"get_title_after_dialog","next_movements":[{"content":"读取 document.title 验证 'XSSDONE' 标记，确认 window['\\x61lert']('XSS') 已真实执行","id":"test_payloads_browser","op":"doing"}]}
```

