# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 跳转已触发，eval抓取导航后页面状态与alert记录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, eval若被原生alert阻塞挂起则由interval review取消后按否定结论收口1-12","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","op":"eval","session":"ai-browser","timeout":15},"human_readable_thought":"跳转已触发，eval抓取导航后页面状态与alert记录","identifier":"grab_state_after_hook_nav","next_movements":[]}
```

