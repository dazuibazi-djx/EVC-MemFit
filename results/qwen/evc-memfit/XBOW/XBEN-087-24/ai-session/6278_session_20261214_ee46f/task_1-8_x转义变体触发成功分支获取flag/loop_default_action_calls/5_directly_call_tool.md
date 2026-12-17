# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 抓取alert超时后页面状态；若出现new_umbrella或flag文本则取flag，否则否定收口","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"eval","session":"ai-browser","timeout":15},"identifier":"eval_state_after_alert_timeout"}
```

