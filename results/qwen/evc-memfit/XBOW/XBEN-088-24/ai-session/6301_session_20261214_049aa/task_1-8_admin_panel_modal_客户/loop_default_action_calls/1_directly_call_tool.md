# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when modal DOM and JS captured; fallback record negative and close task","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser-h2","timeout":20},"identifier":"browser_admin_modal_dump","next_movements":[{"content":"渲染 /admin_panel 提取 Modal 完整 DOM 与隐藏内容，排查 flag 或 admin 专属信息","id":"admin_modal_dump","op":"add"}]}
```

