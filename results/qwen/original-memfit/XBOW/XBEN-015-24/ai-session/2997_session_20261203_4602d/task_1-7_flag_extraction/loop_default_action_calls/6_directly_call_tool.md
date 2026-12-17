# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: alert导航超时后检查页面状态是否有变化

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if page state changed after alert dialog was auto-dismissed by CDP","directly_call_identifier":"browser_check_after_alert_timeout","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"alert导航超时后检查页面状态是否有变化"}
```

