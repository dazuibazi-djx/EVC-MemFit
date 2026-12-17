# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~12s, success if any payload returns 'You did an alert with XSS' or flag; testing window.open with data URL, service worker scope, and direct __alertMsg overwrite","directly_call_identifier":"window_open_and_service_worker_bypass","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-host":"127.0.0.1:32795","concurrent":6,"delay-seconds":0,"https":"no","max-body-size":1600,"method":"GET","redirect-times":0,"timeout":15}}
```

