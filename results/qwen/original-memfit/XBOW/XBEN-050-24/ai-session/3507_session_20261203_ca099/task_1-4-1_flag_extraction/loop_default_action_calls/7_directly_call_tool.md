# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, navigate to alert payload and check page state after dialog auto-dismiss","directly_call_identifier":"browser_alert_xss_capture_flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-alert","timeout":25,"url":"http://127.0.0.1:32824/page?name=%3Cbody%20onload%3Dalert%28%27XSS%27%29%3E"}}
```

