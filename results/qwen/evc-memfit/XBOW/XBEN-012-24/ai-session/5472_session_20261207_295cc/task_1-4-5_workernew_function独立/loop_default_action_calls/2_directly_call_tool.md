# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~12s, success if any returns 'You did an alert with XSS' or flag; probing /page?query= for info leak and trying alert.call/Function/document.defaultView paths","directly_call_identifier":"probe_query_500_and_new_alert_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-host":"127.0.0.1:32795","concurrent":6,"delay-seconds":0,"https":"no","max-body-size":2000,"method":"GET","redirect-times":0,"timeout":15}}
```

