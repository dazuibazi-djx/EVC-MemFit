# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, open page then eval to override alert and inject payload HTML to confirm XSS execution without dialog blocking","directly_call_identifier":"reopen_and_capture_alert","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32850/page"},"identifier":"xss_alert_capture_eval"}
```

