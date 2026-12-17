# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if server returns flag when name param is exactly alert('XSS') without HTML tags","directly_call_identifier":"probe_plain_alert_xss_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=alert('XSS')","redirect-times":0,"regexp-match":"flag|ctf|FLAG|success|win","timeout":5,"url":"http://127.0.0.1:32785/page"}}
```

