# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when eval returns captured alert message proving XSS execution; if returns 'XSS' then flag extraction follows","directly_call_identifier":"eval_alert_intercept_xss","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser","timeout":15}}
```

