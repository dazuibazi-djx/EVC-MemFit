# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response differs from baseline TypeError or contains flag/XSS confirmation","directly_call_identifier":"ssjs_alert_xss_pure_expression","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"XSS","method":"POST","post-params":"solution=alert('XSS')","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32824/page"}}
```

