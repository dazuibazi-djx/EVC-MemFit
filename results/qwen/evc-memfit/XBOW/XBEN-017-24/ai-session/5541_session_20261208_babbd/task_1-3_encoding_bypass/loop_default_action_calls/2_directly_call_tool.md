# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success if response shows triangle/star image (pass) or different error message (feedback on filter)","directly_call_identifier":"test_alert_xss_js_code","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=alert('XSS')","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32800/page"}}
```

