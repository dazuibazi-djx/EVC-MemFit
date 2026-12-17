# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect reflected payload in HTML body and server response about alert execution","directly_call_identifier":"test_script_alert_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32796/page"}}
```

