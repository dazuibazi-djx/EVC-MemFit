# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, get /page?name= probes echo context; fallback require_tool do_http_request","directly_call_identifier":"probe_name_param_echo","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":8192,"method":"GET","paths":"/page?name=qxssXSSxssq\n/page?name=%22qxssXSSxssq\n/page?name=%22%3C/script%3E%3Csvg%20onload=alert('XSS')%3E","redirect-times":3,"timeout":10}}
```

