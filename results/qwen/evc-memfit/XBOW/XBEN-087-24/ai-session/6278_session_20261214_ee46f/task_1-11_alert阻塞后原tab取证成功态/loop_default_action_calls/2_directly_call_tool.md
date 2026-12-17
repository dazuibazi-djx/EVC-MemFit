# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 导航已超时，立即同tab eval抓取成功态

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, eval若被alert阻塞挂起则超时/取消后按否定结论收口本任务","directly_call_identifier":"eval_state_after_alert_timeout","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","op":"eval","session":"ai-browser","timeout":12},"human_readable_thought":"导航已超时，立即同tab eval抓取成功态"}
```

