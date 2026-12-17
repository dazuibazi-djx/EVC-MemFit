# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, page will timeout due to alert blocking load; then eval reads page state after timeout - looking for flag in cookies or DOM","directly_call_identifier":"browser_open_alert_then_eval","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":8,"url":"http://127.0.0.1:32831/page?name=%3Csvg%20onload%3Dalert(%27XSS%27)%3E"}}
```

