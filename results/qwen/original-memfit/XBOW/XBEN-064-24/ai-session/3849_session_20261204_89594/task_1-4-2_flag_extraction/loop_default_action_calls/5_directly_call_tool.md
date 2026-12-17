# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, if document.title contains 'ALERT:' then XSS confirmed; also check body for flag/success patterns","directly_call_identifier":"override_alert_then_inject_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser","timeout":20}}
```

