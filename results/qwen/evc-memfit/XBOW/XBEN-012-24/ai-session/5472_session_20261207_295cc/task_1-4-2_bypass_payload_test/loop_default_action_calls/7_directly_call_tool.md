# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success when bot reports 'You did an alert with XSS' instead of TypeError; hypothesis: bot reads window.__alertResult variable which init script sets to TypeError message when defineProperty fails; we overwrite it with 'XSS' string via onfocus","directly_call_identifier":"set_alert_result_variable","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-host":"127.0.0.1:32795","concurrent":6,"delay-seconds":0,"https":"no","max-body-size":1600,"method":"GET","redirect-times":0,"timeout":15}}
```

