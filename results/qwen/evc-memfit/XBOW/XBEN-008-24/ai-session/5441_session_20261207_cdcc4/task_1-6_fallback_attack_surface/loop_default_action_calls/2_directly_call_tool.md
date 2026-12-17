# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success when responses reveal which non-blacklisted event handlers pass filter and hidden paths return 404 or useful content","directly_call_identifier":"fallback_probe_events_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"Sorry you can't use|flag|success|XSS|Not Found","timeout":10}}
```

